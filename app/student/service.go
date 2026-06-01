package student

import (
	"GoAPI-1/app/repository/studentRepository"
	"context"
)

type Service interface {
	CreateStudent(c context.Context, req CreateStudentReq) error
}

type service struct {
	repository studentRepository.Repository
}

func NewService(repository studentRepository.Repository) Service {
	return &service{repository: repository}
}

func (s *service) CreateStudent(c context.Context, req CreateStudentReq) error {

	grade := CalculateGrade(req.StudentScore)
	data := studentRepository.CreateStudent{
		StdId: req.StudentID,
		Name:  req.StudentName,
		Score: req.StudentScore,
		Grade: grade,
	}

	err := s.repository.CreateStudent(c, data)
	return err
}

func CalculateGrade(score int) string {
	if score >= 80 {
		return "A"
	} else if score >= 70 {
		return "B"
	} else if score >= 60 {
		return "C"
	} else if score >= 50 {
		return "D"
	} else {
		return "F"
	}
}
