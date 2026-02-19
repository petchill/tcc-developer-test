package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	mQuestion "tcc-developer-test-backend/model/question"

	"github.com/labstack/echo/v5"
)

type questionHandler struct {
	questionService mQuestion.QuestionService
}

func NewQuestionHandler(questionService mQuestion.QuestionService) *questionHandler {
	return &questionHandler{
		questionService: questionService,
	}
}

func (h *questionHandler) RegisterRoutes(e *echo.Echo) {
	group := e.Group("/questions")
	group.GET("", h.GetQuestions)
	group.POST("", h.PostQuestions)
	group.DELETE("/:id", h.DeleteQuestionById)

}

func (h *questionHandler) GetQuestions(c *echo.Context) error {
	ctx := c.Request().Context()
	responseData, err := h.questionService.GetAllQuestions(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]string{"status": "ERROR", "error": err.Error()})
	}
	return c.JSON(http.StatusOK, responseData)
}

func validatePayload(payload mQuestion.QuestionResponse) error {
	errorList := []string{}
	if strings.TrimSpace(payload.QuestionText) == "" {
		errorList = append(errorList, "question should not be empty")
	}

	orderMap := map[int]bool{}
	for _, answerOption := range payload.AnswerOptions {
		if answerOption.Order < 1 || answerOption.Order > 4 {
			errorList = append(errorList, "answer option order should be between 1 and 4")
		} else if orderMap[answerOption.Order] {
			errorList = append(errorList, fmt.Sprintf("answer option order %d is duplicated", answerOption.Order))
		} else {
			orderMap[answerOption.Order] = true
		}

		if strings.TrimSpace(answerOption.Text) == "" {
			errorList = append(errorList, fmt.Sprintf("answer option text should not be empty for order %d", answerOption.Order))
		}
	}

	for i := 1; i <= 4; i++ {
		if !orderMap[i] {
			errorList = append(errorList, fmt.Sprintf("answer option order %d is required", i))
		}
	}

	if len(errorList) > 0 {
		return errors.New(strings.Join(errorList, ", "))
	}

	return nil
}

func (h *questionHandler) PostQuestions(c *echo.Context) error {
	ctx := c.Request().Context()
	payload := mQuestion.QuestionResponse{}
	if err := c.Bind(&payload); err != nil {
		log.Println("Bind request body error, ", err.Error())
		return err
	}
	err := validatePayload(payload)
	if err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}
	responseData, err := h.questionService.CreateQuestion(ctx, payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, map[string]string{"status": "ERROR", "error": err.Error()})
	}
	return c.JSON(http.StatusOK, responseData)
}

func (h *questionHandler) DeleteQuestionById(c *echo.Context) error {
	fmt.Println("param", c.Param("id"))
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "ERROR", "error": "id should be number"})
	}

	ctx := c.Request().Context()
	if err := h.questionService.DeleteQuestionById(ctx, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"status": "ERROR", "error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "OK"})
}
