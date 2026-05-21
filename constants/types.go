package constants

type StringContext string

func (s StringContext) String() string {
	return string(s)
}
