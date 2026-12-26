// Package socks — 1-to-1 аналог yt_dlp/socks.py:
// клиент SOCKS4, SOCKS4a и SOCKS5 на чистом Go stdlib (без golang.org/x/net)
// с методом DialContext, совместимым с http.Transport.DialContext.
package socks

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Version задаёт версию протокола SOCKS.
type Version int

const (
	SOCKS4  Version = 4
	SOCKS4A Version = 41
	SOCKS5  Version = 5
)

// Dialer устанавливает TCP-соединения через SOCKS-прокси.
type Dialer struct {
	Version  Version
	Address  string // host:port прокси
	Username string
	Password string
	Base     *net.Dialer
}

// ParseProxyURL создаёт Dialer из URL вида socks5://user:pass@127.0.0.1:1080 или socks4a://host:port.
func ParseProxyURL(raw string) (*Dialer, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("некорректный SOCKS URL: %w", err)
	}
	var ver Version
	switch strings.ToLower(u.Scheme) {
	case "socks5", "socks5h":
		ver = SOCKS5
	case "socks4":
		ver = SOCKS4
	case "socks4a":
		ver = SOCKS4A
	default:
		return nil, fmt.Errorf("неподдерживаемая схема SOCKS: %q", u.Scheme)
	}
	d := &Dialer{
		Version: ver,
		Address: u.Host,
		Base:    &net.Dialer{},
	}
	if u.User != nil {
		d.Username = u.User.Username()
		d.Password, _ = u.User.Password()
	}
	return d, nil
}

// DialContext подключается к целевому addr ("host:port") через SOCKS-прокси.
func (d *Dialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, fmt.Errorf("socks: поддерживается только TCP (получено %q)", network)
	}
	base := d.Base
	if base == nil {
		base = &net.Dialer{}
	}
	conn, err := base.DialContext(ctx, "tcp", d.Address)
	if err != nil {
		return nil, fmt.Errorf("подключение к SOCKS %s: %w", d.Address, err)
	}
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		conn.Close()
		return nil, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		conn.Close()
		return nil, fmt.Errorf("некорректный порт %q", portStr)
	}

	if d.Version == SOCKS5 {
		err = d.handshake5(conn, host, uint16(port))
	} else {
		err = d.handshake4(conn, host, uint16(port))
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func (d *Dialer) handshake5(conn net.Conn, host string, port uint16) error {
	// 1. Выбор метода аутентификации (RFC 1928)
	methods := []byte{0x00} // NO AUTH
	if d.Username != "" {
		methods = append(methods, 0x02) // USERNAME/PASSWORD
	}
	greeting := append([]byte{0x05, byte(len(methods))}, methods...)
	if _, err := conn.Write(greeting); err != nil {
		return err
	}
	var resp [2]byte
	if _, err := io.ReadFull(conn, resp[:]); err != nil {
		return err
	}
	if resp[0] != 0x05 {
		return fmt.Errorf("socks5: неверная версия ответа 0x%02x", resp[0])
	}
	switch resp[1] {
	case 0x00:
		// OK
	case 0x02:
		if err := d.auth5(conn); err != nil {
			return err
		}
	default:
		return fmt.Errorf("socks5: сервер отклонил методы аутентификации (0x%02x)", resp[1])
	}

	// 2. Команда CONNECT (0x01)
	req := BuildSOCKS5Connect(host, port)
	if _, err := conn.Write(req); err != nil {
		return err
	}
	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return err
	}
	if hdr[1] != 0x00 {
		return fmt.Errorf("socks5: ошибка CONNECT (код 0x%02x)", hdr[1])
	}
	// Пропускаем BND.ADDR + BND.PORT
	var skip int
	switch hdr[3] {
	case 0x01:
		skip = 4 + 2
	case 0x04:
		skip = 16 + 2
	case 0x03:
		var ln [1]byte
		if _, err := io.ReadFull(conn, ln[:]); err != nil {
			return err
		}
		skip = int(ln[0]) + 2
	default:
		return fmt.Errorf("socks5: неизвестный тип адреса 0x%02x", hdr[3])
	}
	discard := make([]byte, skip)
	_, err := io.ReadFull(conn, discard)
	return err
}

func (d *Dialer) auth5(conn net.Conn) error {
	if len(d.Username) > 255 || len(d.Password) > 255 {
		return fmt.Errorf("socks5: слишком длинные логин/пароль")
	}
	buf := make([]byte, 0, 3+len(d.Username)+len(d.Password))
	buf = append(buf, 0x01, byte(len(d.Username)))
	buf = append(buf, d.Username...)
	buf = append(buf, byte(len(d.Password)))
	buf = append(buf, d.Password...)
	if _, err := conn.Write(buf); err != nil {
		return err
	}
	var r [2]byte
	if _, err := io.ReadFull(conn, r[:]); err != nil {
		return err
	}
	if r[1] != 0x00 {
		return fmt.Errorf("socks5: неверный логин или пароль")
	}
	return nil
}

// BuildSOCKS5Connect формирует бинарный пакет CONNECT по RFC 1928.
func BuildSOCKS5Connect(host string, port uint16) []byte {
	req := []byte{0x05, 0x01, 0x00}
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			req = append(req, 0x01)
			req = append(req, ip4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		req = append(req, 0x03, byte(len(host)))
		req = append(req, host...)
	}
	var p [2]byte
	binary.BigEndian.PutUint16(p[:], port)
	return append(req, p[:]...)
}

func (d *Dialer) handshake4(conn net.Conn, host string, port uint16) error {
	req := make([]byte, 0, 16+len(d.Username)+len(host))
	req = append(req, 0x04, 0x01)
	var p [2]byte
	binary.BigEndian.PutUint16(p[:], port)
	req = append(req, p[:]...)

	ip := net.ParseIP(host)
	is4a := d.Version == SOCKS4A || ip == nil || ip.To4() == nil
	if is4a {
		req = append(req, 0, 0, 0, 1)
	} else {
		req = append(req, ip.To4()...)
	}
	req = append(req, d.Username...)
	req = append(req, 0x00)
	if is4a {
		req = append(req, host...)
		req = append(req, 0x00)
	}
	if _, err := conn.Write(req); err != nil {
		return err
	}
	var resp [8]byte
	if _, err := io.ReadFull(conn, resp[:]); err != nil {
		return err
	}
	if resp[1] != 0x5a {
		return fmt.Errorf("socks4: запрос отклонён (код 0x%02x)", resp[1])
	}
	return nil
}
