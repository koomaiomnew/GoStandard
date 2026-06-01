package student

type CreateStudentReq struct {
	StudentID    string `json:"studentID"`
	StudentName  string `json:"studentName"`
	StudentScore int    `json:"studentScore"`
}
