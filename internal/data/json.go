package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func ParseJSONRequest(r *http.Request, v any) error {

	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("invalid request body: %w", err)
	}

	var leftover struct{}

	if err := decoder.Decode(&leftover); err != io.EOF {
		return errors.New("trailing data after JSON")
	}

	return nil

}
