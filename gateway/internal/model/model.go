package model

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
	Role  string `json:"role"`
}

type ErrorReply struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type UserReply struct {
	Data User `json:"data"`
}

type LoginReply struct {
	Data struct {
		User             User  `json:"user"`
		SessionTimeoutMs int64 `json:"sessionTimeoutMs"`
	} `json:"data"`
}

type MyselfReply struct {
	Data User `json:"data"`
}

type LogoutReply struct {
	Data *struct{} `json:"data"`
}
