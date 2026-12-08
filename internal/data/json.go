package data

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func ParseJSONRequest(r *http.Request, v any) error {

	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(v)

}
