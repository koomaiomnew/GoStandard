package student

import (
	"GoAPI-1/app/common"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler interface {
	CreateStudent(c *gin.Context)
}

type handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &handler{service: service}
}

func (h *handler) CreateStudent(c *gin.Context) {
	var req CreateStudentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, common.Response{
			Code:    http.StatusBadRequest,
			Message: "ข้อมูลบ่ถืก",
		})
		return
	}

	err := h.service.CreateStudent(c, req)

	if err != nil {
		c.JSON(http.StatusBadGateway, common.Response{
			Code:    http.StatusBadGateway,
			Message: "สร้างบ่เสร็จ",
		})
		return
	}
	c.JSON(http.StatusOK, common.Response{
		Code:    http.StatusOK,
		Message: "สร้างเสร็จ",
	})

}
