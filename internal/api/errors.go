package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func parseAPIError(resp *http.Response, body []byte) *APIError {
	e := &APIError{Status: resp.StatusCode, Raw: body}
	var parsed struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
		Errors []struct {
			Message string `json:"message"`
			Detail  string `json:"detail"`
		} `json:"errors"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		e.Title = parsed.Title
		e.Detail = parsed.Detail
		if len(parsed.Errors) > 0 {
			if e.Title == "" {
				e.Title = firstNonEmpty(parsed.Errors[0].Message, parsed.Errors[0].Detail)
			}
			if e.Detail == "" {
				e.Detail = parsed.Errors[0].Detail
			}
		}
	}
	if e.Title == "" {
		e.Title = firstNonEmpty(http.StatusText(resp.StatusCode), "request failed")
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		e.RateReset = parseRateReset(resp.Header)
	}
	return e
}

func parseRateReset(h http.Header) time.Time {
	v := h.Get("x-rate-limit-reset")
	if v == "" {
		return time.Time{}
	}
	sec, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
