package responser

import (
	"encoding/json"
	"log"
	"net/http"
	"secure-service/statustemplate"
)

func SendJSONResponse(rw http.ResponseWriter, data any, status *statustemplate.Status) {

	setHeaders(rw, status)

	if err := json.NewEncoder(rw).Encode(data); err != nil {

		log.Printf("Error encoding JSON response: %v", err)

		resp := statustemplate.InternalServerError500()

		http.Error(rw, resp.Message, resp.Status)

	}

}

func SendErrorResponse(rw http.ResponseWriter, status *statustemplate.Status) {

	setHeaders(rw, status)
	json.NewEncoder(rw).Encode(status)

}

func setHeaders(rw http.ResponseWriter, status *statustemplate.Status) {

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status.Status)

}
