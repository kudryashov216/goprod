package statustemplate

func InternalServerError500() *Status {

	var status Status
	status.Status = 500
	status.Message = "Internal Server Error"
	return &status

}

func BadRequest400() *Status {

	var status Status
	status.Status = 400
	status.Message = "Bad Request"
	return &status

}

func NotFound404() *Status {

	var status Status
	status.Status = 404
	status.Message = "Not Found"
	return &status

}

func MethodNotAllowed405() *Status {

	var status Status
	status.Status = 405
	status.Message = "Method Not Allowed"
	return &status

}

func OK200() *Status {

	var status Status
	status.Status = 200
	status.Message = "OK"
	return &status

}

func Created201() *Status {
	var status Status
	status.Status = 201
	status.Message = "Created"
	return &status

}

func NoContent204() *Status {

	var status Status
	status.Status = 204
	status.Message = "No Content"
	return &status

}

func CreatedNewStatus(codeStatus int, message string) *Status {

	var status Status
	status.Status = codeStatus
	status.Message = message
	return &status

}
