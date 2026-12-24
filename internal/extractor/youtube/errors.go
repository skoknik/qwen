package youtube

import (
	"errors"
	"fmt"
)

// ErrPlayability — видео недоступно для текущего клиента/IP.
type ErrPlayability struct {
	Status string
	Reason string
}

func (e *ErrPlayability) Error() string {
	return fmt.Sprintf("видео недоступно: %s (%s)", e.Status, e.Reason)
}

func newPlayabilityError(status, reason string) *ErrPlayability {
	return &ErrPlayability{Status: status, Reason: reason}
}

// IsBotCheck возвращает true, если ошибка похожа на "Sign in to confirm you're not a bot".
func IsBotCheck(err error) bool {
	var pe *ErrPlayability
	if errors.As(err, &pe) {
		return pe.Status == "LOGIN_REQUIRED"
	}
	return false
}
