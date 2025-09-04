package authorization

type Driven interface {
	Resource
	Role
	Authorization
}
