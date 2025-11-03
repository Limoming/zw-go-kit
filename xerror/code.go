package xerror

var (
	StatusBadRequest          int = 400 // RFC 7231, 6.5.1
	StatusUnauthorized        int = 401 // RFC 7235, 3.1
	StatusForbidden           int = 403 // RFC 7231, 6.5.3
	StatusNotFound            int = 404 // RFC 7231, 6.5.4
	StatusMethodNotAllowed    int = 405 // RFC 7231, 6.5.5
	StatusInternalServerError int = 500 // RFC 7231, 6.6.1
)

var (
	NotFound               = "NotFound"
	InternalServer         = "InternalServerErr"
	BadRequest             = "BadRequest"
	Unauthorized           = "Unauthorized"
	Forbidden              = "Forbidden"
	ServiceUnavailable     = "ServiceUnavailable"
	GatewayTimeout         = "GatewayTimeout"
	TokenNotExist          = "TokenNotExist"
	TokenExpired           = "TokenExpired"
	TokenInvalid           = "TokenInvalid"
	SignatureInvalid       = "SignatureInvalid"
	NotMatchedActiveDevice = "NotMatchedActiveDevice"
)
