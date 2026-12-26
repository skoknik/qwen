// 1-to-1 реализация yt_dlp/extractor/youtube/jsc/_director.py:
// ExtractorArgPrefix, JsChallengeRequestDirector, InitializeJscDirector,
// ValidateProviderResponse, ValidateResponse, ValidateNsigChallengeOutput, ValidateSigChallengeOutput.
package jsc

import (
	"context"
	"errors"
	"fmt"
)

// ExtractorArgPrefix — префикс аргументов --extractor-args для JSC-провайдеров.
const ExtractorArgPrefix = "youtubejsc-"

// JsChallengeRequestDirector координирует выбор провайдеров и валидацию ответов
// (1-to-1 аналог JsChallengeRequestDirector из jsc/_director.py).
type JsChallengeRequestDirector struct {
	Registry *Registry
	Logger   Logger
}

// InitializeJscDirector создаёт директор на базе DefaultRegistry (аналог initialize_jsc_director).
func InitializeJscDirector(logger Logger) *JsChallengeRequestDirector {
	return &JsChallengeRequestDirector{
		Registry: DefaultRegistry,
		Logger:   logger,
	}
}

// BulkSolve выполняет решение пачки запросов через реестр и валидирует каждый ответ.
func (d *JsChallengeRequestDirector) BulkSolve(ctx context.Context, reqs []JsChallengeRequest) []JsChallengeProviderResponse {
	reg := d.Registry
	if reg == nil {
		reg = DefaultRegistry
	}
	resps := reg.Solve(ctx, reqs)
	for i := range resps {
		if resps[i].Error == nil {
			if err := ValidateProviderResponse(resps[i]); err != nil {
				resps[i].Error = err
			}
		}
	}
	return resps
}

// ValidateProviderResponse проверяет целостность JsChallengeProviderResponse.
func ValidateProviderResponse(resp JsChallengeProviderResponse) error {
	if resp.Error != nil {
		return resp.Error
	}
	if resp.Response == nil {
		return &JsChallengeProviderError{Message: "provider returned nil response", Expected: false}
	}
	return ValidateResponse(resp.Request, *resp.Response)
}

// ValidateResponse проверяет соответствие типа и всех результатов запрошенным челленджам.
func ValidateResponse(req JsChallengeRequest, resp JsChallengeResponse) error {
	if resp.Type != req.Type {
		return fmt.Errorf("jsc: несовпадение типа ответа (%q != %q)", resp.Type, req.Type)
	}
	switch req.Type {
	case ChallengeTypeN:
		return ValidateNsigChallengeOutput(req.Input.Challenges, NChallengeOutput{Results: resp.Results})
	case ChallengeTypeSig:
		return ValidateSigChallengeOutput(req.Input.Challenges, SigChallengeOutput{Results: resp.Results})
	default:
		return fmt.Errorf("jsc: неизвестный тип челленджа %q", req.Type)
	}
}

// ValidateNsigChallengeOutput проверяет, что для каждого входного n-параметра получен непустой ответ.
func ValidateNsigChallengeOutput(challenges []string, out NChallengeOutput) error {
	if len(challenges) > 0 && len(out.Results) == 0 {
		return errors.New("jsc: пустой результат NChallengeOutput")
	}
	for _, ch := range challenges {
		v, ok := out.Results[ch]
		if !ok || v == "" {
			return fmt.Errorf("jsc: отсутствует результат для n-челленджа %q", ch)
		}
	}
	return nil
}

// ValidateSigChallengeOutput проверяет, что для каждой входной подписи получен непустой ответ.
func ValidateSigChallengeOutput(challenges []string, out SigChallengeOutput) error {
	if len(challenges) > 0 && len(out.Results) == 0 {
		return errors.New("jsc: пустой результат SigChallengeOutput")
	}
	for _, ch := range challenges {
		v, ok := out.Results[ch]
		if !ok || v == "" {
			return fmt.Errorf("jsc: отсутствует результат для sig-челленджа %q", ch)
		}
	}
	return nil
}
