package statustemplate

func InternalServerError500() *Status {
	return CreatedNewStatus(500, "Internal Server Error")
}

func BadRequest400() *Status {
	return CreatedNewStatus(400, "Bad Request")
}

func Unauthorized401() *Status {
	return CreatedNewStatus(401, "Unauthorized")
}

func NotFound404() *Status {
	return CreatedNewStatus(404, "Not Found")
}

func MethodNotAllowed405() *Status {
	return CreatedNewStatus(405, "Method Not Allowed")
}

func OK200() *Status {
	return CreatedNewStatus(200, "OK")
}

func Created201() *Status {
	return CreatedNewStatus(201, "Created")
}

func NoContent204() *Status {
	return CreatedNewStatus(204, "No Content")
}

func CreatedNewStatus(codeStatus int, message string) *Status {

	var status Status
	status.Status = codeStatus
	status.Message = message
	return &status

}
