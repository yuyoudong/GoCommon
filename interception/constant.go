package interception

// InfoName Use middleware/v1.NewContextWithUser to create a new context
// including given user. User middleware/v1.UserFromContext to get user from
// context.
const InfoName = "info"

const Token = "token"
const TokenType = "token_type" //TokenTypeUser or TokenTypeClient

const StatusCode = "StatusCode"

const (
	TokenTypeUser = iota
	TokenTypeClient
)

const (
	PermissionScope = "scope"
)
