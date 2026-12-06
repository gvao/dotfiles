package domain

// Command represents an intention to perform an action on the domain.
type Command interface {
	CommandName() string
}
