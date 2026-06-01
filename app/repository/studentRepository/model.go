package studentRepository

type CreateStudent struct {
	StdId string
	Name  string
	Score int
	Grade string
}

func (CreateStudent) TableName() string {
	return "students"
}
