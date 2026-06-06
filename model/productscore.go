package model

import (
	"errors"
	"strings"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

type ProductScoreProduct struct {
	Id                    int            `json:"id"`
	UserId                int            `json:"user_id" gorm:"index;not null"`
	ProductConversationId string         `json:"product_conversation_id" gorm:"type:varchar(64);index"`
	Name                  string         `json:"name" gorm:"type:varchar(255);not null"`
	Description           string         `json:"description" gorm:"type:text"`
	SourceUrl             string         `json:"source_url" gorm:"type:text"`
	Url                   string         `json:"url" gorm:"type:text"`
	Platform              string         `json:"platform" gorm:"type:varchar(64);default:''"`
	Category              string         `json:"category" gorm:"type:varchar(128);default:''"`
	Brand                 string         `json:"brand" gorm:"type:varchar(128);default:''"`
	TargetMarket          string         `json:"target_market" gorm:"type:varchar(255);default:''"`
	Price                 *float64       `json:"price,omitempty"`
	Cost                  *float64       `json:"cost,omitempty"`
	Notes                 string         `json:"notes" gorm:"type:text"`
	Status                string         `json:"status" gorm:"type:varchar(32);default:'draft'"`
	ImageUrl              string         `json:"image_url" gorm:"type:text"`
	ExtraInfo             string         `json:"extra_info" gorm:"type:text"`
	CreatedTime           int64          `json:"created_time" gorm:"type:bigint"`
	UpdatedTime           int64          `json:"updated_time" gorm:"type:bigint"`
	DeletedAt             gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProductScoreDimension struct {
	Id           int            `json:"id"`
	DimensionKey string         `json:"key" gorm:"type:varchar(128);not null;uniqueIndex"`
	Name         string         `json:"name" gorm:"type:varchar(128);not null"`
	EnglishName  string         `json:"english_name" gorm:"type:varchar(128)"`
	Category     string         `json:"category" gorm:"type:varchar(128);index"`
	Layer        string         `json:"layer" gorm:"type:varchar(128);index"`
	Description  string         `json:"description" gorm:"type:text"`
	Question     string         `json:"question" gorm:"type:text"`
	Rubric       string         `json:"rubric" gorm:"type:text"`
	Weight       float64        `json:"weight" gorm:"default:1"`
	IsVeto       bool           `json:"is_veto"`
	Sort         int            `json:"sort" gorm:"index"`
	Status       int            `json:"status" gorm:"default:1;index"`
	CreatedTime  int64          `json:"created_time" gorm:"type:bigint"`
	UpdatedTime  int64          `json:"updated_time" gorm:"type:bigint"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProductScoreReport struct {
	Id              int            `json:"id"`
	ProductId       int            `json:"product_id" gorm:"index;not null"`
	UserId          int            `json:"user_id" gorm:"index;not null"`
	Engine          string         `json:"engine" gorm:"type:varchar(32);default:'fallback'"`
	Model           string         `json:"model" gorm:"type:varchar(128);default:''"`
	ScoreModel      string         `json:"score_model" gorm:"type:varchar(128);default:''"`
	TotalScore      float64        `json:"total_score"`
	WeightedScore   float64        `json:"weighted_score"`
	Grade           string         `json:"grade" gorm:"type:varchar(16);default:''"`
	Verdict         string         `json:"verdict" gorm:"type:varchar(64);default:''"`
	Summary         string         `json:"summary" gorm:"type:text"`
	ShortSummary    string         `json:"short_summary" gorm:"type:varchar(255);default:''"`
	LayerScores     string         `json:"layer_scores" gorm:"type:text"`
	ProfitModel     string         `json:"profit_model" gorm:"type:text"`
	MachineResult   string         `json:"machine_result" gorm:"type:text"`
	DimensionScores string         `json:"dimension_scores" gorm:"type:text"`
	ReportMarkdown  string         `json:"report_markdown" gorm:"type:text"`
	RawResponse     string         `json:"raw_response" gorm:"type:text"`
	CreatedTime     int64          `json:"created_time" gorm:"type:bigint"`
	UpdatedTime     int64          `json:"updated_time" gorm:"type:bigint"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProductScoreInput struct {
	Id                    int            `json:"id"`
	ProductId             int            `json:"product_id" gorm:"index;not null"`
	UserId                int            `json:"user_id" gorm:"index;not null"`
	Data                  string         `json:"data" gorm:"type:text"`
	SourceStatuses        string         `json:"source_statuses" gorm:"type:text"`
	MissingRequiredFields string         `json:"missing_required_fields" gorm:"type:text"`
	AIDraftMarkdown       string         `json:"ai_draft_markdown" gorm:"type:text"`
	Status                string         `json:"status" gorm:"type:varchar(32);default:'draft'"`
	CreatedTime           int64          `json:"created_time" gorm:"type:bigint"`
	UpdatedTime           int64          `json:"updated_time" gorm:"type:bigint"`
	DeletedAt             gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProductScoreChatMessage struct {
	Id                    int            `json:"id"`
	ProductId             int            `json:"product_id" gorm:"index;not null"`
	UserId                int            `json:"user_id" gorm:"index;not null"`
	ProductConversationId string         `json:"product_conversation_id" gorm:"type:varchar(64);index"`
	Role                  string         `json:"role" gorm:"type:varchar(32);not null"`
	Content               string         `json:"content" gorm:"type:text;not null"`
	Metadata              string         `json:"metadata" gorm:"type:text"`
	CreatedTime           int64          `json:"created_time" gorm:"type:bigint"`
	UpdatedTime           int64          `json:"updated_time" gorm:"type:bigint"`
	DeletedAt             gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProductScoreMessage = ProductScoreChatMessage

func CreateProductScoreProduct(product *ProductScoreProduct) error {
	now := common.GetTimestamp()
	product.CreatedTime = now
	product.UpdatedTime = now
	return DB.Create(product).Error
}

func BackfillMissingProductScoreConversations() error {
	var products []*ProductScoreProduct
	if err := DB.Where("product_conversation_id = '' OR product_conversation_id IS NULL").Find(&products).Error; err != nil {
		return err
	}
	for _, product := range products {
		product.ProductConversationId = "psconv_" + common.GetUUID()
		if err := SaveProductScoreProduct(product); err != nil {
			return err
		}
		if err := BackfillProductScoreChatMessageConversationId(product.UserId, product.Id, product.ProductConversationId); err != nil {
			return err
		}
	}
	return nil
}

func ListUserProductScoreProducts(userId int, offset int, limit int) ([]*ProductScoreProduct, int64, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	baseQuery := DB.Model(&ProductScoreProduct{}).Where("user_id = ?", userId)
	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var products []*ProductScoreProduct
	err := baseQuery.Order("id desc").Offset(offset).Limit(limit).Find(&products).Error
	return products, total, err
}

func ListProductScoreProducts(userId int, startIdx int, num int) ([]*ProductScoreProduct, error) {
	products, _, err := ListUserProductScoreProducts(userId, startIdx, num)
	return products, err
}

func CountProductScoreProducts(userId int) (int64, error) {
	var count int64
	err := DB.Model(&ProductScoreProduct{}).Where("user_id = ?", userId).Count(&count).Error
	return count, err
}

func GetProductScoreProduct(userId int, productId int) (*ProductScoreProduct, error) {
	var product ProductScoreProduct
	err := DB.Where("user_id = ? AND id = ?", userId, productId).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func UpdateProductScoreProduct(userId int, productId int, updates map[string]any) (*ProductScoreProduct, error) {
	if len(updates) == 0 {
		return GetProductScoreProduct(userId, productId)
	}
	updates["updated_time"] = common.GetTimestamp()
	err := DB.Model(&ProductScoreProduct{}).Where("user_id = ? AND id = ?", userId, productId).Updates(updates).Error
	if err != nil {
		return nil, err
	}
	return GetProductScoreProduct(userId, productId)
}

func SaveProductScoreProduct(product *ProductScoreProduct) error {
	product.UpdatedTime = common.GetTimestamp()
	return DB.Save(product).Error
}

func BackfillProductScoreChatMessageConversationId(userId int, productId int, conversationId string) error {
	if conversationId == "" {
		return nil
	}
	return DB.Model(&ProductScoreChatMessage{}).
		Where("user_id = ? AND product_id = ? AND (product_conversation_id = '' OR product_conversation_id IS NULL)", userId, productId).
		Update("product_conversation_id", conversationId).Error
}

func HasProductScoreChatMessageEvent(userId int, productId int, conversationId string, eventType string) (bool, error) {
	conversationId = strings.TrimSpace(conversationId)
	eventType = strings.TrimSpace(eventType)
	if conversationId == "" || eventType == "" {
		return false, nil
	}
	var count int64
	err := DB.Model(&ProductScoreChatMessage{}).
		Where("user_id = ? AND product_id = ? AND product_conversation_id = ?", userId, productId, conversationId).
		Where("metadata LIKE ? AND metadata LIKE ?", "%event_type%", "%"+eventType+"%").
		Count(&count).Error
	return count > 0, err
}

func DeleteProductScoreProduct(userId int, productId int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("user_id = ? AND id = ?", userId, productId).Delete(&ProductScoreProduct{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := tx.Where("user_id = ? AND product_id = ?", userId, productId).Delete(&ProductScoreReport{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND product_id = ?", userId, productId).Delete(&ProductScoreInput{}).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ? AND product_id = ?", userId, productId).Delete(&ProductScoreChatMessage{}).Error
	})
}

func GetLatestProductScoreInput(userId int, productId int) (*ProductScoreInput, error) {
	var input ProductScoreInput
	err := DB.Where("user_id = ? AND product_id = ?", userId, productId).Order("id desc").First(&input).Error
	if err != nil {
		return nil, err
	}
	return &input, nil
}

func SaveProductScoreInput(input *ProductScoreInput) error {
	now := common.GetTimestamp()
	if input.Id == 0 {
		input.CreatedTime = now
	}
	input.UpdatedTime = now
	return DB.Save(input).Error
}

func UpsertProductScoreInput(input *ProductScoreInput) error {
	existing, err := GetLatestProductScoreInput(input.UserId, input.ProductId)
	if err == nil {
		input.Id = existing.Id
		input.CreatedTime = existing.CreatedTime
	}
	return SaveProductScoreInput(input)
}

func SaveProductScoreReport(report *ProductScoreReport) error {
	now := common.GetTimestamp()
	report.CreatedTime = now
	report.UpdatedTime = now
	return DB.Create(report).Error
}

func CreateProductScoreReport(report *ProductScoreReport) error {
	return SaveProductScoreReport(report)
}

func GetLatestProductScoreReport(userId int, productId int) (*ProductScoreReport, error) {
	var report ProductScoreReport
	err := DB.Where("user_id = ? AND product_id = ?", userId, productId).Order("id desc").First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func GetProductScoreLatestReport(productId int, userId int) (*ProductScoreReport, error) {
	return GetLatestProductScoreReport(userId, productId)
}

func ListProductScoreDimensions() ([]*ProductScoreDimension, error) {
	var dimensions []*ProductScoreDimension
	err := DB.Where("status = ?", 1).Order("sort asc, id asc").Find(&dimensions).Error
	return dimensions, err
}

func SaveProductScoreDimensions(dimensions []*ProductScoreDimension) error {
	now := common.GetTimestamp()
	return DB.Transaction(func(tx *gorm.DB) error {
		for _, dimension := range dimensions {
			if dimension.DimensionKey == "" {
				return errors.New("dimension key is required")
			}
			dimension.UpdatedTime = now
			if dimension.Status == 0 {
				dimension.Status = 1
			}
			attrs := *dimension
			if attrs.CreatedTime == 0 {
				attrs.CreatedTime = now
			}
			if err := tx.Where("dimension_key = ?", dimension.DimensionKey).Assign(attrs).FirstOrCreate(dimension).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func ListProductScoreChatMessages(userId int, productId int, offset int, limit int) ([]*ProductScoreChatMessage, int64, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 500 {
		limit = 500
	}
	baseQuery := DB.Model(&ProductScoreChatMessage{}).Where("user_id = ? AND product_id = ?", userId, productId)
	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var messages []*ProductScoreChatMessage
	err := baseQuery.Order("id asc").Offset(offset).Limit(limit).Find(&messages).Error
	return messages, total, err
}

func ListProductScoreMessages(productId int, userId int) ([]*ProductScoreMessage, error) {
	messages, _, err := ListProductScoreChatMessages(userId, productId, 0, 100)
	return messages, err
}

func CreateProductScoreChatMessage(message *ProductScoreChatMessage) error {
	now := common.GetTimestamp()
	message.CreatedTime = now
	message.UpdatedTime = now
	return DB.Create(message).Error
}

func CreateProductScoreMessage(message *ProductScoreMessage) error {
	return CreateProductScoreChatMessage(message)
}
