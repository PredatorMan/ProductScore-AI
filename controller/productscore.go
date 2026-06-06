package controller

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

func ListProductScoreProducts(c *gin.Context) {
	userId := c.GetInt("id")
	pageInfo := common.GetPageQuery(c)
	products, total, err := service.ListProductScoreProducts(userId, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(products)
	common.ApiSuccess(c, pageInfo)
}

func CreateProductScoreProduct(c *gin.Context) {
	userId := c.GetInt("id")
	req := dto.ProductScoreProductCreateRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	product, err := service.CreateProductScoreProduct(userId, req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, product)
}

func GetProductScoreProduct(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	product, err := service.GetProductScoreProduct(userId, productId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, product)
}

func UpdateProductScoreProduct(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req := dto.ProductScoreProductUpdateRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	product, err := service.UpdateProductScoreProduct(userId, productId, req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, product)
}

func DeleteProductScoreProduct(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := service.DeleteProductScoreProduct(userId, productId); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func GetProductScoreInput(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	input, err := service.GetProductScoreInput(userId, productId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, input)
}

func SaveProductScoreInput(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req := dto.ProductScoreInputRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	input, err := service.SaveProductScoreInput(userId, productId, req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, input)
}

func CompleteProductScoreInputWithAI(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req := dto.ProductScoreInputAIRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	input, err := runProductScoreInputCompletion(c, userId, productId, req.Model, req.Content)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, input)
}

func ScoreProduct(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req := dto.ProductScoreRequest{}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			common.ApiError(c, err)
			return
		}
	}
	scoreModel := strings.TrimSpace(req.ScoreModel)
	if scoreModel == "" {
		scoreModel = strings.TrimSpace(req.Model)
	}
	if scoreModel == "" {
		common.ApiError(c, errors.New("score model is required"))
		return
	}

	product, err := service.GetProductScoreProductModel(userId, productId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	currentInput, _ := service.GetProductScoreInput(userId, productId)
	if service.ProductScoreInputNeedsCompletion(currentInput) {
		if _, err := runProductScoreInputCompletion(c, userId, productId, scoreModel, "使用当前产品名称、链接、图片、备注和已有字段进行保守结构化补全，用于后续正式评分。"); err != nil {
			common.ApiError(c, err)
			return
		}
	}
	relayBody, err := service.BuildProductScoreRelayRequest(product, scoreModel)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	statusCode, responseBody, err := runProductScoreRelay(c, relayBody)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		common.ApiError(c, fmt.Errorf("ai scoring failed: %s", string(responseBody)))
		return
	}
	result, err := service.ParseProductScoreRelayResponse(product, scoreModel, responseBody)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	report, err := service.SaveProductScoreResult(userId, productId, scoreModel, result)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, report)
}

func ScoreProductScoreProduct(c *gin.Context) {
	ScoreProduct(c)
}

func ListProductScoreDimensions(c *gin.Context) {
	common.ApiSuccess(c, service.ListProductScoreDimensions())
}

func GetProductScoreDimensions(c *gin.Context) {
	ListProductScoreDimensions(c)
}

func GetLatestProductScoreReport(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	report, err := service.GetLatestProductScoreReport(userId, productId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, report)
}

func GetProductScoreLatestReport(c *gin.Context) {
	GetLatestProductScoreReport(c)
}

func ListProductScoreMessages(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo := common.GetPageQuery(c)
	messages, total, err := service.ListProductScoreChatMessages(userId, productId, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(messages)
	common.ApiSuccess(c, pageInfo)
}

func CreateProductScoreMessage(c *gin.Context) {
	userId := c.GetInt("id")
	productId, err := parseProductScoreProductID(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req := dto.ProductScoreChatMessageCreateRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ApiError(c, err)
		return
	}
	chatModel := strings.TrimSpace(req.Model)
	if chatModel == "" {
		common.ApiError(c, errors.New("chat model is required"))
		return
	}
	product, err := service.GetProductScoreProductModel(userId, productId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	history, _, err := service.ListProductScoreChatMessages(userId, productId, 0, 100)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	latestReport, _ := service.GetLatestProductScoreReport(userId, productId)
	userMessage, err := service.CreateProductScoreChatMessage(userId, productId, req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	relayBody, err := service.BuildProductScoreChatRelayRequest(product, latestReport, history, req.Content, chatModel)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	statusCode, responseBody, err := runProductScoreRelay(c, relayBody)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		common.ApiError(c, fmt.Errorf("ai chat failed: %s", string(responseBody)))
		return
	}
	assistantContent, err := service.ParseProductScoreChatRelayResponse(responseBody)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	assistantMessage, err := service.CreateProductScoreChatMessage(userId, productId, dto.ProductScoreChatMessageCreateRequest{
		Role:    "assistant",
		Content: assistantContent,
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{
		"user_message":      userMessage,
		"assistant_message": assistantMessage,
	})
}

func parseProductScoreProductID(c *gin.Context) (int, error) {
	id := c.Param("id")
	if id == "" {
		id = c.Param("product_id")
	}
	return strconv.Atoi(id)
}

func runProductScoreInputCompletion(c *gin.Context, userId int, productId int, modelName string, content string) (*dto.ProductScoreInputResponse, error) {
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return nil, errors.New("input model is required")
	}
	product, err := service.GetProductScoreProductModel(userId, productId)
	if err != nil {
		return nil, err
	}
	currentInput, _ := service.GetProductScoreInput(userId, productId)
	relayBody, err := service.BuildProductScoreInputRelayRequest(product, currentInput, content, modelName)
	if err != nil {
		return nil, err
	}
	statusCode, responseBody, err := runProductScoreRelay(c, relayBody)
	if err != nil {
		return nil, err
	}
	if statusCode < http.StatusOK || statusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("ai input completion failed: %s", string(responseBody))
	}
	result, err := service.ParseProductScoreInputRelayResponse(responseBody)
	if err != nil {
		return nil, err
	}
	return service.SaveProductScoreInputExtraction(userId, productId, result)
}

func runProductScoreRelay(c *gin.Context, requestBody []byte) (int, []byte, error) {
	oldRequest := c.Request
	oldWriter := c.Writer
	oldStorage, hadOldStorage := c.Get(common.KeyBodyStorage)
	oldUseAccessToken, hadOldUseAccessToken := c.Get("use_access_token")

	storage, err := common.CreateBodyStorage(requestBody)
	if err != nil {
		return 0, nil, err
	}
	defer storage.Close()

	relayRequest, err := http.NewRequest(http.MethodPost, "/pg/chat/completions", bytes.NewReader(requestBody))
	if err != nil {
		return 0, nil, err
	}
	relayRequest.Header = oldRequest.Header.Clone()
	relayRequest.Header.Set("Content-Type", "application/json")
	relayRequest.Body = io.NopCloser(storage)
	relayRequest.ContentLength = int64(len(requestBody))

	recorder := newProductScoreRelayRecorder(oldWriter)
	c.Request = relayRequest
	c.Writer = recorder
	c.Set(common.KeyBodyStorage, storage)
	c.Set("use_access_token", false)
	defer func() {
		c.Request = oldRequest
		c.Writer = oldWriter
		if hadOldStorage {
			c.Set(common.KeyBodyStorage, oldStorage)
		} else {
			c.Set(common.KeyBodyStorage, nil)
		}
		if hadOldUseAccessToken {
			c.Set("use_access_token", oldUseAccessToken)
		} else {
			c.Set("use_access_token", nil)
		}
	}()

	Playground(c)
	return recorder.Status(), recorder.Body(), nil
}

type productScoreRelayRecorder struct {
	gin.ResponseWriter
	header http.Header
	body   bytes.Buffer
	status int
	wrote  bool
}

func newProductScoreRelayRecorder(parent gin.ResponseWriter) *productScoreRelayRecorder {
	return &productScoreRelayRecorder{
		ResponseWriter: parent,
		header:         http.Header{},
		status:         http.StatusOK,
	}
}

func (r *productScoreRelayRecorder) Header() http.Header {
	return r.header
}

func (r *productScoreRelayRecorder) WriteHeader(code int) {
	if r.wrote {
		return
	}
	r.status = code
	r.wrote = true
}

func (r *productScoreRelayRecorder) WriteHeaderNow() {
	r.wrote = true
}

func (r *productScoreRelayRecorder) Write(data []byte) (int, error) {
	if !r.wrote {
		r.WriteHeader(http.StatusOK)
	}
	return r.body.Write(data)
}

func (r *productScoreRelayRecorder) WriteString(s string) (int, error) {
	return r.Write([]byte(s))
}

func (r *productScoreRelayRecorder) Status() int {
	return r.status
}

func (r *productScoreRelayRecorder) Size() int {
	return r.body.Len()
}

func (r *productScoreRelayRecorder) Written() bool {
	return r.wrote
}

func (r *productScoreRelayRecorder) Body() []byte {
	return r.body.Bytes()
}
