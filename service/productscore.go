package service

import (
	"bytes"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
)

const productScoreMockModel = "productscore-local-v1"

var productScoreRequiredInputFields = []string{
	"product.definition",
	"product.target_platform",
	"product.target_country",
	"pricing_cost.selling_price.value",
	"pricing_cost.purchase_cost.value",
	"pricing_cost.first_leg_shipping.value",
	"pricing_cost.last_mile_shipping.value",
	"pricing_cost.platform_commission_rate.value",
	"pricing_cost.acos.value",
	"supply_chain.moq",
	"supply_chain.production_days",
	"logistics_compliance.required_certifications",
	"ip_patent.trademark_patent_checked",
	"user_business_assumption.first_batch_budget",
	"user_business_assumption.expected_payback_days",
}

var productScoreInputFieldPaths = []string{
	"product.raw_name",
	"product.standard_name_cn",
	"product.standard_name_en",
	"product.category",
	"product.definition",
	"product.target_platform",
	"product.target_country",
	"product.target_users",
	"product.source_url",
	"product.image_url",
	"pricing_cost.selling_price.value",
	"pricing_cost.selling_price.currency",
	"pricing_cost.purchase_cost.value",
	"pricing_cost.purchase_cost.currency",
	"pricing_cost.weight_kg.value",
	"pricing_cost.package_size_cm.length",
	"pricing_cost.package_size_cm.width",
	"pricing_cost.package_size_cm.height",
	"pricing_cost.first_leg_shipping.value",
	"pricing_cost.first_leg_shipping.currency",
	"pricing_cost.last_mile_shipping.value",
	"pricing_cost.last_mile_shipping.currency",
	"pricing_cost.platform_commission_rate.value",
	"pricing_cost.payment_fee_rate.value",
	"pricing_cost.acos.value",
	"pricing_cost.return_rate.value",
	"pricing_cost.other_cost.value",
	"supply_chain.supplier_count",
	"supply_chain.moq",
	"supply_chain.sample_days",
	"supply_chain.production_days",
	"supply_chain.in_stock",
	"supply_chain.customizable",
	"supply_chain.backup_supplier",
	"logistics_compliance.has_battery",
	"logistics_compliance.has_liquid",
	"logistics_compliance.has_powder",
	"logistics_compliance.has_magnet",
	"logistics_compliance.food_contact",
	"logistics_compliance.children_related",
	"logistics_compliance.electronics",
	"logistics_compliance.required_certifications",
	"logistics_compliance.supplier_can_provide_certifications",
	"logistics_compliance.platform_restriction_checked",
	"logistics_compliance.special_logistics_requirement",
	"ip_patent.has_brand_or_ip_element",
	"ip_patent.similar_to_known_brand",
	"ip_patent.trademark_patent_checked",
	"ip_patent.authorization_available",
	"ip_patent.design_or_print_risk",
	"market_competition.tiktok_video_count",
	"market_competition.tiktok_viral_views",
	"market_competition.amazon_monthly_sales_estimate",
	"market_competition.competitor_price_range",
	"market_competition.competitor_review_count",
	"market_competition.top_brand_count",
	"market_competition.google_trends",
	"market_competition.substitutes",
	"content_influencer.video_angles",
	"content_influencer.first_3_second_hooks",
	"content_influencer.has_visual_change",
	"content_influencer.has_before_after",
	"content_influencer.has_demo",
	"content_influencer.has_asmr_or_satisfying",
	"content_influencer.has_novelty",
	"content_influencer.suitable_influencers",
	"content_influencer.influencer_cost_estimate",
	"user_business_assumption.reason_to_choose",
	"user_business_assumption.main_concern",
	"user_business_assumption.first_batch_budget",
	"user_business_assumption.expected_payback_days",
}

var productScoreLayerMeta = map[string]dto.ProductScoreLayerScore{
	"p0":         {Max: 40, Weight: 0.35},
	"p1":         {Max: 20, Weight: 0.20},
	"expansion":  {Max: 45, Weight: 0.15},
	"capital":    {Max: 5, Weight: 0.05},
	"blindspots": {Max: 30, Weight: 0.25},
}

var productScoreLayerAliases = map[string]string{
	"P0":         "p0",
	"P1":         "p1",
	"Extension":  "expansion",
	"Expansion":  "expansion",
	"Capital":    "capital",
	"Blindspot":  "blindspots",
	"Blindspots": "blindspots",
}

var ProductScoreDimensions = []dto.ProductScoreDimension{
	{Key: "time_to_market", Index: 1, Name: "时效性", EnglishName: "Time-to-Market", Category: "P0否决", Layer: "P0", Description: "从定品到上架的全链路时间窗口。", Weight: 4.375, IsVeto: true, Question: "从今天决定做这个产品，到平台卖出第一单需要多少天？", Sort: 10},
	{Key: "ip_patent", Index: 2, Name: "IP/专利风险", EnglishName: "IP & Patent Risk", Category: "P0否决", Layer: "P0", Description: "外观、发明、商标、版权等知识产权侵权风险。", Weight: 4.375, IsVeto: true, Question: "这款产品会不会带来律师函、下架、封店或扣货风险？", Sort: 20},
	{Key: "logistics", Index: 3, Name: "物流合规", EnglishName: "Logistics Compliance", Category: "P0否决", Layer: "P0", Description: "运输限制、危险品认证、特殊物流和跨境清关。", Weight: 4.375, IsVeto: true, Question: "产品能否正规运输到目标市场仓库？", Sort: 30},
	{Key: "content_shootability", Index: 4, Name: "内容可拍性", EnglishName: "Content Shootability", Category: "P0否决", Layer: "P0", Description: "产品能否在短视频里快速形成视觉钩子。", Weight: 4.375, IsVeto: true, Question: "15秒内能否拍出让陌生人停下滑动的视频？", Sort: 40},
	{Key: "profit_cushion", Index: 5, Name: "利润垫", EnglishName: "Profit Cushion", Category: "P0否决", Layer: "P0", Description: "毛利空间是否覆盖物流、佣金、广告、退货和试错。", Weight: 4.375, IsVeto: true, Question: "扣除所有隐性成本后还有足够利润吗？", Sort: 50},
	{Key: "after_sales", Index: 6, Name: "售后复杂度", EnglishName: "After-Sales Complexity", Category: "P0否决", Layer: "P0", Description: "退货率、投诉、使用复杂度和人工售后成本。", Weight: 4.375, IsVeto: true, Question: "售后工作量会不会吞掉利润和运营精力？", Sort: 60},
	{Key: "market_access", Index: 7, Name: "合规准入", EnglishName: "Market Access Compliance", Category: "P0否决", Layer: "P0", Description: "目标市场强制认证、禁售品类和平台准入。", Weight: 4.375, IsVeto: true, Question: "产品能不能合法在目标市场和平台销售？", Sort: 70},
	{Key: "supply_stability", Index: 8, Name: "供应稳定性", EnglishName: "Supply Stability", Category: "P0否决", Layer: "P0", Description: "供应商可靠性、产能弹性、质量一致性和断供风险。", Weight: 4.375, IsVeto: true, Question: "卖起来后供应链能否稳定跟上？", Sort: 80},
	{Key: "market_size", Index: 9, Name: "市场规模", EnglishName: "Market Size", Category: "P1竞争", Layer: "P1", Description: "目标市场需求体量和增长空间。", Weight: 5, Question: "目标市场需求是否足够支撑投入？", Sort: 90},
	{Key: "competition", Index: 10, Name: "竞争强度", EnglishName: "Competition Intensity", Category: "P1竞争", Layer: "P1", Description: "竞品密度、头部垄断和新卖家切入空间。", Weight: 5, Question: "现有竞争是否仍有切入窗口？", Sort: 100},
	{Key: "pricing", Index: 11, Name: "定价空间", EnglishName: "Pricing Space", Category: "P1竞争", Layer: "P1", Description: "售价、感知价值和用户冲动消费区间匹配度。", Weight: 5, Question: "价格是否容易转化且能支撑利润？", Sort: 110},
	{Key: "creator_match", Index: 12, Name: "达人匹配", EnglishName: "Creator Match", Category: "P1竞争", Layer: "P1", Description: "达人类型、内容角度和合作可行性。", Weight: 5, Question: "是否容易找到适合卖这个品的达人？", Sort: 120},
	{Key: "repurchase", Index: 13, Name: "复购潜力", EnglishName: "Repurchase Potential", Category: "扩展深度", Layer: "Extension", Description: "耗材、礼品、升级和多次购买潜力。", Weight: 1.875, Question: "用户会不会再次购买或推荐购买？", Sort: 130},
	{Key: "growth_trend", Index: 14, Name: "增长趋势", EnglishName: "Growth Trend", Category: "扩展深度", Layer: "Extension", Description: "搜索、内容、销量和品类热度趋势。", Weight: 1.875, Question: "需求趋势是在上升还是衰退？", Sort: 140},
	{Key: "seasonality", Index: 15, Name: "季节性", EnglishName: "Seasonality", Category: "扩展深度", Layer: "Extension", Description: "销售窗口是否集中在短季节或事件周期。", Weight: 1.875, Question: "季节窗口会不会限制库存和内容节奏？", Sort: 150},
	{Key: "brandability", Index: 16, Name: "品牌化空间", EnglishName: "Brandability", Category: "扩展深度", Layer: "Extension", Description: "通过品牌、包装、体验和故事拉开差异的空间。", Weight: 1.875, Question: "这个品能否从白牌变成品牌资产？", Sort: 160},
	{Key: "supply_control", Index: 17, Name: "供控壁垒", EnglishName: "Supply Control", Category: "扩展深度", Layer: "Extension", Description: "定制、独家、质量、供应链控制和可复制性。", Weight: 1.875, Question: "竞争者是否很容易复制你的供应方案？", Sort: 170},
	{Key: "sku_matrix", Index: 18, Name: "SKU矩阵", EnglishName: "SKU Matrix", Category: "扩展深度", Layer: "Extension", Description: "颜色、规格、容量、套装和系列扩展潜力。", Weight: 1.875, Question: "是否能扩展出稳定的SKU矩阵？", Sort: 180},
	{Key: "regulatory_stability", Index: 19, Name: "法规稳定性", EnglishName: "Regulatory Stability", Category: "扩展深度", Layer: "Extension", Description: "法规变化和认证要求是否可预期。", Weight: 1.875, Question: "规则是否稳定，是否可能突然提高门槛？", Sort: 190},
	{Key: "scene_depth", Index: 20, Name: "场景深度", EnglishName: "Scene Depth", Category: "扩展深度", Layer: "Extension", Description: "使用场景是否足够丰富以支撑长期内容。", Weight: 1.875, Question: "能否持续拍出不同场景的内容？", Sort: 200},
	{Key: "platform_fit", Index: 21, Name: "平台适配性", EnglishName: "Platform Fit", Category: "扩展深度", Layer: "Extension", Description: "产品是否匹配TikTok、Amazon、独立站等平台逻辑。", Weight: 1.875, Question: "产品是否放对了平台和销售渠道？", Sort: 210},
	{Key: "roi_payback", Index: 22, Name: "ROI与回本周期", EnglishName: "ROI & Payback", Category: "资金效率", Layer: "Capital", Description: "首批投入回收速度和投入产出比。", Weight: 5, Question: "投进去的钱多久能回到口袋？", Sort: 220},
	{Key: "cultural_fit", Index: 23, Name: "文化适配性", EnglishName: "Cultural Fit", Category: "盲区直击", Layer: "Blindspot", Description: "功能、设计、颜色、文案和内容风格是否匹配目标市场。", Weight: 4.1667, Question: "目标市场用户会不会觉得别扭或误解？", Sort: 230},
	{Key: "content_dna", Index: 24, Name: "内容基因", EnglishName: "Content DNA", Category: "盲区直击", Layer: "Blindspot", Description: "平台算法偏好、互动潜力和用户自分享意愿。", Weight: 4.1667, IsVeto: true, Question: "拍出来的内容有没有被算法和用户喜欢的基因？", Sort: 240},
	{Key: "cross_market", Index: 25, Name: "跨市场验证", EnglishName: "Cross-Market Validation", Category: "盲区直击", Layer: "Blindspot", Description: "品类在相邻或成熟市场是否有需求验证。", Weight: 4.1667, IsVeto: true, Question: "需求是否已经在其他市场被验证？", Sort: 250},
	{Key: "influencer_ecosystem", Index: 26, Name: "达人生态健全度", EnglishName: "Influencer Ecosystem", Category: "盲区直击", Layer: "Blindspot", Description: "达人数、质量、活跃度、合作模式和内容多样性。", Weight: 4.1667, Question: "目标市场是否有足够达人能帮你卖？", Sort: 260},
	{Key: "platform_policy", Index: 27, Name: "平台政策风险", EnglishName: "Platform Policy Risk", Category: "盲区直击", Layer: "Blindspot", Description: "平台对品类态度是扶持、中性、限制还是收紧。", Weight: 4.1667, Question: "平台政策会不会突然限制这个品类？", Sort: 270},
	{Key: "substitution", Index: 28, Name: "替代品/破坏性风险", EnglishName: "Substitution & Disruption", Category: "盲区直击", Layer: "Blindspot", Description: "直接替代、概念替代和技术变化风险。", Weight: 4.1667, Question: "用户不买你时会买什么，未来会不会被替代？", Sort: 280},
}

func CreateProductScoreProduct(userId int, req dto.ProductScoreProductCreateRequest) (*dto.ProductScoreProductResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = firstNonEmpty(req.SourceUrl, req.Url, req.ImageUrl)
	}
	if name == "" {
		return nil, errors.New("product name, url, or image is required")
	}
	if len(name) > 120 {
		name = name[:120]
	}
	product := &model.ProductScoreProduct{
		UserId:                userId,
		ProductConversationId: newProductConversationId(),
		Name:                  name,
		Description:           strings.TrimSpace(req.Description),
		SourceUrl:             strings.TrimSpace(req.SourceUrl),
		Url:                   strings.TrimSpace(req.Url),
		Platform:              strings.TrimSpace(req.Platform),
		Category:              strings.TrimSpace(req.Category),
		Brand:                 strings.TrimSpace(req.Brand),
		TargetMarket:          strings.TrimSpace(req.TargetMarket),
		Price:                 req.Price,
		Cost:                  req.Cost,
		Notes:                 strings.TrimSpace(req.Notes),
		Status:                strings.TrimSpace(req.Status),
		ImageUrl:              strings.TrimSpace(req.ImageUrl),
	}
	if product.Status == "" {
		product.Status = "draft"
	}
	extraInfo, err := marshalMap(req.ExtraInfo)
	if err != nil {
		return nil, err
	}
	product.ExtraInfo = extraInfo
	if err := model.CreateProductScoreProduct(product); err != nil {
		return nil, err
	}
	_ = appendProductScoreConversationEvent(product, "product_created", buildProductCreatedConversationContent(product), nil)
	return productToResponse(product), nil
}

func ListProductScoreProducts(userId int, offset int, limit int) ([]dto.ProductScoreProductResponse, int64, error) {
	products, total, err := model.ListUserProductScoreProducts(userId, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	responses := make([]dto.ProductScoreProductResponse, 0, len(products))
	for _, product := range products {
		responses = append(responses, *productToResponse(product))
	}
	return responses, total, nil
}

func GetProductScoreProduct(userId int, productId int) (*dto.ProductScoreProductResponse, error) {
	product, err := model.GetProductScoreProduct(userId, productId)
	if err != nil {
		return nil, err
	}
	return productToResponse(product), nil
}

func UpdateProductScoreProduct(userId int, productId int, req dto.ProductScoreProductUpdateRequest) (*dto.ProductScoreProductResponse, error) {
	updates := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("product name is required")
		}
		updates["name"] = name
	}
	if req.Description != nil {
		updates["description"] = strings.TrimSpace(*req.Description)
	}
	if req.SourceUrl != nil {
		updates["source_url"] = strings.TrimSpace(*req.SourceUrl)
	}
	if req.Url != nil {
		updates["url"] = strings.TrimSpace(*req.Url)
	}
	if req.Platform != nil {
		updates["platform"] = strings.TrimSpace(*req.Platform)
	}
	if req.Category != nil {
		updates["category"] = strings.TrimSpace(*req.Category)
	}
	if req.Brand != nil {
		updates["brand"] = strings.TrimSpace(*req.Brand)
	}
	if req.TargetMarket != nil {
		updates["target_market"] = strings.TrimSpace(*req.TargetMarket)
	}
	if req.Price != nil {
		updates["price"] = req.Price
	}
	if req.Cost != nil {
		updates["cost"] = req.Cost
	}
	if req.Notes != nil {
		updates["notes"] = strings.TrimSpace(*req.Notes)
	}
	if req.Status != nil {
		updates["status"] = strings.TrimSpace(*req.Status)
	}
	if req.ImageUrl != nil {
		updates["image_url"] = strings.TrimSpace(*req.ImageUrl)
	}
	if req.ExtraInfo != nil {
		extraInfo, err := marshalMap(req.ExtraInfo)
		if err != nil {
			return nil, err
		}
		updates["extra_info"] = extraInfo
	}
	product, err := model.UpdateProductScoreProduct(userId, productId, updates)
	if err != nil {
		return nil, err
	}
	return productToResponse(product), nil
}

func DeleteProductScoreProduct(userId int, productId int) error {
	return model.DeleteProductScoreProduct(userId, productId)
}

func GetProductScoreInput(userId int, productId int) (*dto.ProductScoreInputResponse, error) {
	product, err := model.GetProductScoreProduct(userId, productId)
	if err != nil {
		return nil, err
	}
	input, err := model.GetLatestProductScoreInput(userId, productId)
	if err == nil {
		return inputToResponse(input), nil
	}
	defaultInput := buildDefaultProductScoreInput(product)
	defaultInput.UserId = userId
	defaultInput.ProductId = productId
	defaultInput.Status = "draft"
	return inputToResponse(defaultInput), nil
}

func SaveProductScoreInput(userId int, productId int, req dto.ProductScoreInputRequest) (*dto.ProductScoreInputResponse, error) {
	if _, err := model.GetProductScoreProduct(userId, productId); err != nil {
		return nil, err
	}
	data, err := marshalMap(req.Data)
	if err != nil {
		return nil, err
	}
	sourceStatuses, err := marshalStringMap(req.SourceStatuses)
	if err != nil {
		return nil, err
	}
	missingFields, err := marshalStringSlice(req.MissingRequiredFields)
	if err != nil {
		return nil, err
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "draft"
	}
	input := &model.ProductScoreInput{
		UserId:                userId,
		ProductId:             productId,
		Data:                  data,
		SourceStatuses:        sourceStatuses,
		MissingRequiredFields: missingFields,
		AIDraftMarkdown:       strings.TrimSpace(req.AIDraftMarkdown),
		Status:                status,
	}
	if err := model.UpsertProductScoreInput(input); err != nil {
		return nil, err
	}
	return inputToResponse(input), nil
}

func SaveProductScoreInputExtraction(userId int, productId int, result dto.ProductScoreInputRequest) (*dto.ProductScoreInputResponse, error) {
	product, err := model.GetProductScoreProduct(userId, productId)
	if err != nil {
		return nil, err
	}
	defaultInput := inputToResponse(buildDefaultProductScoreInput(product))
	currentInput, _ := GetProductScoreInput(userId, productId)
	data := mergeProductScoreInputData(defaultInput.Data, currentInput.Data, result.Data)
	sourceStatuses := mergeProductScoreSourceStatuses(defaultInput.SourceStatuses, currentInput.SourceStatuses, result.SourceStatuses, data)
	normalizeProductScoreInputData(data)
	enrichProductScoreInputData(product, data, sourceStatuses)
	result.Data = data
	result.SourceStatuses = sourceStatuses
	result.MissingRequiredFields = detectMissingProductScoreInputFields(result.Data)
	if len(result.MissingRequiredFields) == 0 {
		result.Status = "ready"
	} else {
		result.Status = "draft"
	}
	input, err := SaveProductScoreInput(userId, productId, result)
	if err != nil {
		return nil, err
	}
	_ = appendProductScoreConversationEvent(product, "input_completed", buildProductInputConversationContent(product, input), map[string]any{
		"input_id":               input.Id,
		"status":                 input.Status,
		"missing_required_count": len(input.MissingRequiredFields),
	})
	return input, nil
}

func ProductScoreInputNeedsCompletion(input *dto.ProductScoreInputResponse) bool {
	if input == nil {
		return true
	}
	return len(input.MissingRequiredFields) > 0 || strings.TrimSpace(input.Status) != "ready"
}

func ListProductScoreDimensions() []dto.ProductScoreDimensionResponse {
	dimensions, err := model.ListProductScoreDimensions()
	if err != nil || len(dimensions) == 0 {
		return append([]dto.ProductScoreDimensionResponse(nil), ProductScoreDimensions...)
	}
	responses := make([]dto.ProductScoreDimensionResponse, 0, len(dimensions))
	for _, dimension := range dimensions {
		responses = append(responses, dto.ProductScoreDimensionResponse{
			Id:          dimension.Id,
			Key:         dimension.DimensionKey,
			Name:        dimension.Name,
			EnglishName: dimension.EnglishName,
			Category:    dimension.Category,
			Layer:       dimension.Layer,
			Description: dimension.Description,
			Question:    dimension.Question,
			Rubric:      unmarshalStringSlice(dimension.Rubric),
			Weight:      dimension.Weight,
			IsVeto:      dimension.IsVeto,
			Sort:        dimension.Sort,
		})
	}
	return responses
}

func SeedDefaultProductScoreDimensions() error {
	dimensions := make([]*model.ProductScoreDimension, 0, len(ProductScoreDimensions))
	for _, dimension := range ProductScoreDimensions {
		rubric, err := marshalStringSlice(dimension.Rubric)
		if err != nil {
			return err
		}
		dimensions = append(dimensions, &model.ProductScoreDimension{
			DimensionKey: dimension.Key,
			Name:         dimension.Name,
			EnglishName:  dimension.EnglishName,
			Category:     dimension.Category,
			Layer:        dimension.Layer,
			Description:  dimension.Description,
			Question:     dimension.Question,
			Rubric:       rubric,
			Weight:       dimension.Weight,
			IsVeto:       dimension.IsVeto,
			Sort:         dimension.Sort,
			Status:       1,
		})
	}
	return model.SaveProductScoreDimensions(dimensions)
}

func ScoreProduct(userId int, productId int, req dto.ProductScoreRequest) (*dto.ProductScoreReportResponse, error) {
	product, err := model.GetProductScoreProduct(userId, productId)
	if err != nil {
		return nil, err
	}
	scoreModel := strings.TrimSpace(req.ScoreModel)
	if scoreModel == "" {
		scoreModel = strings.TrimSpace(req.Model)
	}
	if scoreModel == "" {
		scoreModel = os.Getenv("PRODUCTSCORE_AI_MODEL")
	}
	if scoreModel == "" {
		scoreModel = productScoreMockModel
	}
	result := scoreProductDeterministic(product, scoreModel)
	if productScoreAIConfigured() {
		if aiResult, err := scoreProductWithConfiguredAI(product, scoreModel); err == nil {
			result = aiResult
		} else {
			result.RawResponse = "AI scoring fallback: " + err.Error()
		}
	}
	return SaveProductScoreResult(userId, productId, scoreModel, result)
}

func GetProductScoreProductModel(userId int, productId int) (*model.ProductScoreProduct, error) {
	return model.GetProductScoreProduct(userId, productId)
}

func BuildProductScoreInputRelayRequest(product *model.ProductScoreProduct, currentInput *dto.ProductScoreInputResponse, userContent string, inputModel string) ([]byte, error) {
	inputModel = strings.TrimSpace(inputModel)
	if inputModel == "" {
		return nil, errors.New("input model is required")
	}
	briefJSON, _ := common.Marshal(productScoreBrief(product))
	currentJSON, _ := common.Marshal(currentInput)
	requiredJSON, _ := common.Marshal(productScoreRequiredInputFields)
	prompt := fmt.Sprintf(`你是“全渠道电商选品输入信息结构化助手”。只返回严格 JSON，不要 Markdown 解释。

任务：根据用户提供的产品名称、链接、图片、描述、备注和当前已填写信息，补全标准选品输入项。不能正式打分，不能输出 28 维分数。

核心规则：
1. 每个字段必须标记来源状态：用户提供、AI推断、待用户确认、待补充、不适用。
2. 用户明确提供的字段必须保留；没有明确数据时可以给“合理区间/常见经验值/待验证判断”，但 source_status 必须是 AI推断 或 待用户确认。
3. 必须尽量补全所有字段，不要只返回用户已经写过的几项。价格、成本、物流、认证、竞品、达人、预算这些字段如果没有精确值，也要给可用于初筛的保守估计。
4. missing_required_fields 只列出完全无法判断、仍不适合用于初筛的关键项。
5. can_start_scoring 只有在关键字段齐全或已有保守估计时才为 true。

必须覆盖这些关键字段路径：%s

推荐完整字段：
- product: raw_name, standard_name_cn, standard_name_en, category, definition, target_platform, target_country, target_users, source_url, image_url
- pricing_cost: selling_price.value, purchase_cost.value, weight_kg.value, package_size_cm.length/width/height, first_leg_shipping.value, last_mile_shipping.value, platform_commission_rate.value, payment_fee_rate.value, acos.value, return_rate.value, other_cost.value
- supply_chain: supplier_count, moq, sample_days, production_days, in_stock, customizable, backup_supplier
- logistics_compliance: has_battery, has_liquid, has_powder, has_magnet, food_contact, children_related, electronics, required_certifications, supplier_can_provide_certifications, platform_restriction_checked, special_logistics_requirement
- ip_patent: has_brand_or_ip_element, similar_to_known_brand, trademark_patent_checked, authorization_available, design_or_print_risk
- market_competition: tiktok_video_count, tiktok_viral_views, amazon_monthly_sales_estimate, competitor_price_range, competitor_review_count, top_brand_count, google_trends, substitutes
- content_influencer: video_angles, first_3_second_hooks, has_visual_change, has_before_after, has_demo, has_asmr_or_satisfying, has_novelty, suitable_influencers, influencer_cost_estimate
- user_business_assumption: reason_to_choose, main_concern, first_batch_budget, expected_payback_days

产品基础信息：%s
当前结构化输入：%s
用户本次补充：%s

返回 JSON 结构：
{
  "data": {
    "product": {},
    "pricing_cost": {},
    "supply_chain": {},
    "logistics_compliance": {},
    "ip_patent": {},
    "market_competition": {},
    "content_influencer": {},
    "user_business_assumption": {}
  },
  "source_statuses": {"product.raw_name":"用户提供"},
  "missing_required_fields": [],
  "ai_draft_markdown": "简短说明哪些字段已补、哪些仍需确认",
  "status": "draft"
}`, string(requiredJSON), string(briefJSON), string(currentJSON), strings.TrimSpace(userContent))

	body := productScoreChatCompletionRequest{
		Model:       inputModel,
		Temperature: 0.2,
		Messages: []productScoreChatCompletionMessage{
			{Role: "system", Content: "Return parseable JSON only."},
			{Role: "user", Content: prompt},
		},
		ResponseFormat: map[string]string{"type": "json_object"},
	}
	return common.Marshal(body)
}

func ParseProductScoreInputRelayResponse(responseBody []byte) (dto.ProductScoreInputRequest, error) {
	var completion productScoreChatCompletionResponse
	if err := common.Unmarshal(responseBody, &completion); err != nil {
		return dto.ProductScoreInputRequest{}, err
	}
	if len(completion.Choices) == 0 {
		return dto.ProductScoreInputRequest{}, errors.New("ai input extraction returned no choices")
	}
	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	if content == "" {
		return dto.ProductScoreInputRequest{}, errors.New("ai input extraction returned empty content")
	}
	var result dto.ProductScoreInputRequest
	if err := common.UnmarshalJsonStr(extractProductScoreJSON(content), &result); err != nil {
		return dto.ProductScoreInputRequest{}, err
	}
	if result.Data == nil {
		result.Data = map[string]any{}
	}
	if result.SourceStatuses == nil {
		result.SourceStatuses = map[string]string{}
	}
	if result.AIDraftMarkdown == "" {
		result.AIDraftMarkdown = "AI 已根据当前信息补全产品输入项，请检查待确认和待补充字段。"
	}
	return result, nil
}

func BuildProductScoreRelayRequest(product *model.ProductScoreProduct, scoreModel string) ([]byte, error) {
	scoreModel = strings.TrimSpace(scoreModel)
	if scoreModel == "" {
		return nil, errors.New("score model is required")
	}

	dimensionsJSON, _ := common.Marshal(ProductScoreDimensions)
	briefJSON, _ := common.Marshal(productScoreBrief(product))
	input, _ := GetProductScoreInput(product.UserId, product.Id)
	inputJSON, _ := common.Marshal(input)
	prompt := fmt.Sprintf(`你是“全渠道电商 28 维五层全链路选品评分官”。只返回严格 JSON，不要 Markdown 解释。
Product brief: %s
Structured product input: %s
28-dimension rubric: %s
Rules:
1. 先根据 Structured product input 做打分前校验。关键字段缺失时保守估算，并在 reason/risk/needs_verification 中标记；P0 不允许乐观高估。
2. dimension_scores 必须包含全部 28 维，key 使用 rubric exact key，score 可用 1-5 或 0-100；越高越好。
3. 按五层权重输出 layer_scores：p0, p1, expansion, capital, blindspots。
4. weighted_score 是 0-100 加权总分；total_score 是 0-100 展示总分；summary 是 1-2 句总结；short_summary 是表格中几个字的超短中文总结。
5. verdict 必须是 go, caution, no_go 之一。一票否决不能被总分抵消。
6. 同时输出 profit_model 和 machine_result。
JSON shape:
{"raw_total":105,"total_score":78,"weighted_score":81,"grade":"B","verdict":"go","summary":"中文短总结","short_summary":"小测可做","layer_scores":{"p0":{"score":30,"max":40,"normalized":75,"weight":0.35,"contribution":26.25}},"profit_model":{},"machine_result":{},"dimension_scores":[{"key":"time_to_market","score":4,"reason":"中文理由","evidence":"证据","suggestion":"建议","risk":"风险","veto_hit":false,"confidence":"medium"}],"report_markdown":"完整中文报告 Markdown"}`, string(briefJSON), string(inputJSON), string(dimensionsJSON))

	body := productScoreChatCompletionRequest{
		Model:       scoreModel,
		Temperature: 0.2,
		Messages: []productScoreChatCompletionMessage{
			{Role: "system", Content: "Return parseable JSON only."},
			{Role: "user", Content: prompt},
		},
		ResponseFormat: map[string]string{"type": "json_object"},
	}
	return common.Marshal(body)
}

func ParseProductScoreRelayResponse(product *model.ProductScoreProduct, scoreModel string, responseBody []byte) (dto.ProductScoreResult, error) {
	var completion productScoreChatCompletionResponse
	if err := common.Unmarshal(responseBody, &completion); err != nil {
		return dto.ProductScoreResult{}, err
	}
	if len(completion.Choices) == 0 {
		return dto.ProductScoreResult{}, errors.New("ai scoring returned no choices")
	}

	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	if content == "" {
		return dto.ProductScoreResult{}, errors.New("ai scoring returned empty content")
	}

	var result dto.ProductScoreResult
	if err := common.UnmarshalJsonStr(extractProductScoreJSON(content), &result); err != nil {
		return dto.ProductScoreResult{}, err
	}
	result.Engine = "new-api-relay"
	result.Model = scoreModel
	result.RawResponse = content
	return normalizeProductScoreAIResult(product, result), nil
}

func BuildProductScoreChatRelayRequest(product *model.ProductScoreProduct, latestReport *dto.ProductScoreReportResponse, history []dto.ProductScoreChatMessageResponse, userContent string, chatModel string) ([]byte, error) {
	chatModel = strings.TrimSpace(chatModel)
	if chatModel == "" {
		return nil, errors.New("chat model is required")
	}
	userContent = strings.TrimSpace(userContent)
	if userContent == "" {
		return nil, errors.New("message content is required")
	}

	briefJSON, _ := common.Marshal(productScoreBrief(product))
	conversationId := ensureProductConversation(product)
	reportContext := "No product score report has been generated yet."
	if latestReport != nil {
		reportContext = strings.TrimSpace(latestReport.ReportMarkdown)
		if reportContext == "" {
			reportContext = strings.TrimSpace(latestReport.Summary)
		}
	}

	messages := []productScoreChatCompletionMessage{
		{
			Role: "system",
			Content: fmt.Sprintf(`You are a product selection copilot for this product.
Answer in Chinese unless the user asks otherwise.
Use the product brief and latest score report as context. Be practical, specific, and do not invent facts not present in the context.
Product brief: %s
Product conversation id: %s
Latest score report: %s`, string(briefJSON), conversationId, reportContext),
		},
	}
	for _, item := range history {
		role := strings.TrimSpace(item.Role)
		if role != "assistant" && role != "user" {
			role = "user"
		}
		content := strings.TrimSpace(item.Content)
		if content == "" {
			continue
		}
		messages = append(messages, productScoreChatCompletionMessage{Role: role, Content: content})
	}
	messages = append(messages, productScoreChatCompletionMessage{Role: "user", Content: userContent})

	body := productScoreChatCompletionRequest{
		Model:       chatModel,
		Temperature: 0.4,
		Messages:    messages,
	}
	return common.Marshal(body)
}

func ParseProductScoreChatRelayResponse(responseBody []byte) (string, error) {
	var completion productScoreChatCompletionResponse
	if err := common.Unmarshal(responseBody, &completion); err != nil {
		return "", err
	}
	if len(completion.Choices) == 0 {
		return "", errors.New("ai chat returned no choices")
	}
	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	if content == "" {
		return "", errors.New("ai chat returned empty content")
	}
	return content, nil
}

func SaveProductScoreResult(userId int, productId int, scoreModel string, result dto.ProductScoreResult) (*dto.ProductScoreReportResponse, error) {
	scoreJSON, err := common.Marshal(result.DimensionScores)
	if err != nil {
		return nil, err
	}
	layerJSON, err := common.Marshal(result.LayerScores)
	if err != nil {
		return nil, err
	}
	profitJSON, err := common.Marshal(result.ProfitModel)
	if err != nil {
		return nil, err
	}
	machineJSON, err := common.Marshal(result.MachineResult)
	if err != nil {
		return nil, err
	}
	report := &model.ProductScoreReport{
		UserId:          userId,
		ProductId:       productId,
		Engine:          result.Engine,
		Model:           result.Model,
		ScoreModel:      scoreModel,
		TotalScore:      result.TotalScore,
		WeightedScore:   result.WeightedScore,
		Grade:           result.Grade,
		Verdict:         result.Verdict,
		Summary:         result.Summary,
		ShortSummary:    result.ShortSummary,
		LayerScores:     string(layerJSON),
		ProfitModel:     string(profitJSON),
		MachineResult:   string(machineJSON),
		DimensionScores: string(scoreJSON),
		ReportMarkdown:  result.ReportMarkdown,
		RawResponse:     result.RawResponse,
	}
	if err := model.SaveProductScoreReport(report); err != nil {
		return nil, err
	}
	product, err := model.GetProductScoreProduct(userId, productId)
	if err == nil {
		product.Status = "scored"
		_ = model.SaveProductScoreProduct(product)
		_ = appendProductScoreConversationEvent(product, "score_report", buildProductScoreConversationContent(product, reportToResponse(report)), map[string]any{
			"report_id":       report.Id,
			"score_model":     scoreModel,
			"weighted_score":  result.WeightedScore,
			"total_score":     result.TotalScore,
			"grade":           result.Grade,
			"verdict":         result.Verdict,
			"p0_status":       result.P0Status,
			"short_summary":   result.ShortSummary,
			"report_markdown": result.ReportMarkdown,
		})
	}
	return reportToResponse(report), nil
}

func ScoreProductScoreProduct(product *model.ProductScoreProduct, requestedModel string) (dto.ProductScoreResult, error) {
	scoreModel := strings.TrimSpace(requestedModel)
	if scoreModel == "" {
		scoreModel = os.Getenv("PRODUCTSCORE_AI_MODEL")
	}
	if scoreModel == "" {
		scoreModel = productScoreMockModel
	}
	if productScoreAIConfigured() {
		result, err := scoreProductWithConfiguredAI(product, scoreModel)
		if err == nil {
			return result, nil
		}
	}
	return scoreProductDeterministic(product, scoreModel), nil
}

type productScoreChatCompletionRequest struct {
	Model          string                              `json:"model"`
	Messages       []productScoreChatCompletionMessage `json:"messages"`
	Temperature    float64                             `json:"temperature,omitempty"`
	ResponseFormat map[string]string                   `json:"response_format,omitempty"`
}

type productScoreChatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type productScoreChatCompletionResponse struct {
	Choices []struct {
		Message productScoreChatCompletionMessage `json:"message"`
	} `json:"choices"`
}

func productScoreAIConfigured() bool {
	return strings.TrimSpace(os.Getenv("PRODUCTSCORE_AI_BASE_URL")) != "" && strings.TrimSpace(os.Getenv("PRODUCTSCORE_AI_API_KEY")) != ""
}

func scoreProductWithConfiguredAI(product *model.ProductScoreProduct, scoreModel string) (dto.ProductScoreResult, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PRODUCTSCORE_AI_BASE_URL")), "/")
	apiKey := strings.TrimSpace(os.Getenv("PRODUCTSCORE_AI_API_KEY"))
	if baseURL == "" || apiKey == "" {
		return dto.ProductScoreResult{}, errors.New("PRODUCTSCORE_AI_BASE_URL or PRODUCTSCORE_AI_API_KEY is not configured")
	}
	if scoreModel == "" || scoreModel == productScoreMockModel {
		scoreModel = strings.TrimSpace(os.Getenv("PRODUCTSCORE_AI_MODEL"))
	}
	if scoreModel == "" {
		scoreModel = "gpt-4o-mini"
	}

	dimensionsJSON, _ := common.Marshal(ProductScoreDimensions)
	briefJSON, _ := common.Marshal(productScoreBrief(product))
	prompt := fmt.Sprintf(`You are a cross-border content-commerce product selection analyst. Return strict JSON only, with no Markdown.
Product brief: %s
28-dimension rubric: %s
Rules:
1. Every dimension score must be a 0-100 number; higher is better.
2. A P0 dimension below 60 means veto_hit=true. content_dna below 60 and cross_market below 40 also mean veto_hit=true.
3. weighted_score is the 0-100 weighted total. total_score is the 0-100 average.
4. verdict must be one of: go, caution, no_go.
5. dimension_scores must include all 28 dimensions and use the exact rubric keys.
JSON shape:
{"total_score":78,"weighted_score":81,"grade":"B","verdict":"go","summary":"Short Chinese summary","dimension_scores":[{"key":"time_to_market","score":80,"reason":"Chinese reason","evidence":"Evidence","suggestion":"Suggestion","risk":"Risk","veto_hit":false,"confidence":"medium"}]}`, string(briefJSON), string(dimensionsJSON))

	body := productScoreChatCompletionRequest{
		Model:       scoreModel,
		Temperature: 0.2,
		Messages: []productScoreChatCompletionMessage{
			{Role: "system", Content: "Return parseable JSON only."},
			{Role: "user", Content: prompt},
		},
		ResponseFormat: map[string]string{"type": "json_object"},
	}
	reqBytes, err := common.Marshal(body)
	if err != nil {
		return dto.ProductScoreResult{}, err
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/chat/completions", bytes.NewReader(reqBytes))
	if err != nil {
		return dto.ProductScoreResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client := http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return dto.ProductScoreResult{}, err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return dto.ProductScoreResult{}, fmt.Errorf("ai scoring failed: %s", string(respBytes))
	}

	var completion productScoreChatCompletionResponse
	if err := common.Unmarshal(respBytes, &completion); err != nil {
		return dto.ProductScoreResult{}, err
	}
	if len(completion.Choices) == 0 {
		return dto.ProductScoreResult{}, errors.New("ai scoring returned no choices")
	}
	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	var result dto.ProductScoreResult
	if err := common.UnmarshalJsonStr(content, &result); err != nil {
		return dto.ProductScoreResult{}, err
	}
	result.Engine = "ai"
	result.Model = scoreModel
	result.RawResponse = content
	return normalizeProductScoreAIResult(product, result), nil
}

func productScoreBrief(product *model.ProductScoreProduct) map[string]any {
	return map[string]any{
		"id":                      product.Id,
		"product_conversation_id": ensureProductConversation(product),
		"name":                    product.Name,
		"description":             product.Description,
		"source_url":              product.SourceUrl,
		"url":                     product.Url,
		"platform":                product.Platform,
		"category":                product.Category,
		"brand":                   product.Brand,
		"target_market":           product.TargetMarket,
		"price":                   product.Price,
		"cost":                    product.Cost,
		"notes":                   product.Notes,
		"extra_info":              product.ExtraInfo,
	}
}

func normalizeProductScoreAIResult(product *model.ProductScoreProduct, result dto.ProductScoreResult) dto.ProductScoreResult {
	scoreByKey := make(map[string]dto.ProductScoreDimensionScore, len(result.DimensionScores))
	for _, score := range result.DimensionScores {
		scoreByKey[score.Key] = score
	}
	normalized := make([]dto.ProductScoreDimensionScore, 0, len(ProductScoreDimensions))
	for _, dimension := range ProductScoreDimensions {
		score := scoreByKey[dimension.Key]
		score.Key = dimension.Key
		score.Index = dimension.Index
		score.Name = dimension.Name
		score.Category = dimension.Category
		score.Layer = dimension.Layer
		score.Weight = dimension.Weight
		score.IsVeto = dimension.IsVeto
		if score.Score > 0 && score.Score <= 5 {
			score.Score = score.Score * 20
		}
		if score.Score < 0 {
			score.Score = 0
		}
		if score.Score > 100 {
			score.Score = 100
		}
		if score.Reason == "" {
			score.Reason = buildScoreReason(score.Score, dimension.Name, product)
		}
		if score.Suggestion == "" {
			score.Suggestion = buildScoreSuggestion(score.Score, dimension.Name)
		}
		if score.Risk == "" {
			score.Risk = buildScoreRisk(score.Score, dimension.Name)
		}
		if score.Confidence == "" {
			score.Confidence = "medium"
		}
		if dimension.IsVeto && ((dimension.Layer == "P0" && score.Score < 60) || (dimension.Key == "content_dna" && score.Score < 60) || (dimension.Key == "cross_market" && score.Score < 40)) {
			score.VetoHit = true
		}
		normalized = append(normalized, score)
	}
	result.DimensionScores = normalized
	result.TotalScore = roundScore(averageScore(normalized))
	result.WeightedScore = calculateWeightedScore(normalized)
	result.RawTotal = calculateRawTotal(normalized)
	result.LayerScores = calculateLayerScores(normalized)
	if result.Grade == "" {
		result.Grade = scoreGrade(result.WeightedScore)
	}
	if result.Verdict == "" {
		result.Verdict = scoreVerdict(result.WeightedScore, hasVetoHit(normalized))
	}
	if result.Summary == "" {
		result.Summary = buildProductScoreSummary(product, normalized)
	}
	if result.ShortSummary == "" {
		result.ShortSummary = buildProductScoreShortSummary(result.WeightedScore, result.Verdict, hasVetoHit(normalized))
	}
	if result.ProfitModel == nil {
		result.ProfitModel = buildFallbackProfitModel(product)
	}
	if result.MachineResult == nil {
		result.MachineResult = buildMachineProductScoreResult(product, result)
	}
	if result.ReportMarkdown == "" {
		result.ReportMarkdown = buildProductScoreMarkdown(product, normalized, result.Summary)
	}
	return result
}

func GetLatestProductScoreReport(userId int, productId int) (*dto.ProductScoreReportResponse, error) {
	if _, err := model.GetProductScoreProduct(userId, productId); err != nil {
		return nil, err
	}
	report, err := model.GetLatestProductScoreReport(userId, productId)
	if err != nil {
		return nil, err
	}
	return reportToResponse(report), nil
}

func ListProductScoreChatMessages(userId int, productId int, offset int, limit int) ([]dto.ProductScoreChatMessageResponse, int64, error) {
	product, err := model.GetProductScoreProduct(userId, productId)
	if err != nil {
		return nil, 0, err
	}
	if err := ensureProductScoreConversationTimeline(product); err != nil {
		return nil, 0, err
	}
	messages, total, err := model.ListProductScoreChatMessages(userId, productId, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	responses := make([]dto.ProductScoreChatMessageResponse, 0, len(messages))
	for _, message := range messages {
		responses = append(responses, *messageToResponse(message))
	}
	return responses, total, nil
}

func CreateProductScoreChatMessage(userId int, productId int, req dto.ProductScoreChatMessageCreateRequest) (*dto.ProductScoreChatMessageResponse, error) {
	product, err := model.GetProductScoreProduct(userId, productId)
	if err != nil {
		return nil, err
	}
	conversationId := ensureProductConversation(product)
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "user"
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errors.New("message content is required")
	}
	metadata, err := marshalMap(req.Metadata)
	if err != nil {
		return nil, err
	}
	message := &model.ProductScoreChatMessage{
		UserId:                userId,
		ProductId:             productId,
		ProductConversationId: conversationId,
		Role:                  role,
		Content:               content,
		Metadata:              metadata,
	}
	if err := model.CreateProductScoreChatMessage(message); err != nil {
		return nil, err
	}
	return messageToResponse(message), nil
}

func newProductConversationId() string {
	return "psconv_" + common.GetUUID()
}

func ensureProductConversation(product *model.ProductScoreProduct) string {
	if product == nil {
		return ""
	}
	conversationId := strings.TrimSpace(product.ProductConversationId)
	if conversationId == "" {
		conversationId = newProductConversationId()
		product.ProductConversationId = conversationId
		_ = model.SaveProductScoreProduct(product)
	}
	_ = model.BackfillProductScoreChatMessageConversationId(product.UserId, product.Id, conversationId)
	return conversationId
}

func ensureProductScoreConversationTimeline(product *model.ProductScoreProduct) error {
	if product == nil {
		return nil
	}
	conversationId := ensureProductConversation(product)
	if conversationId == "" {
		return nil
	}
	if ok, err := model.HasProductScoreChatMessageEvent(product.UserId, product.Id, conversationId, "product_created"); err != nil {
		return err
	} else if !ok {
		if err := appendProductScoreConversationEvent(product, "product_created", buildProductCreatedConversationContent(product), nil); err != nil {
			return err
		}
	}
	if input, err := model.GetLatestProductScoreInput(product.UserId, product.Id); err == nil && input != nil {
		if ok, err := model.HasProductScoreChatMessageEvent(product.UserId, product.Id, conversationId, "input_completed"); err != nil {
			return err
		} else if !ok {
			inputResponse := inputToResponse(input)
			if err := appendProductScoreConversationEvent(product, "input_completed", buildProductInputConversationContent(product, inputResponse), map[string]any{
				"input_id":                 input.Id,
				"input_status":             inputResponse.Status,
				"missing_required_fields":  inputResponse.MissingRequiredFields,
				"missing_required_count":   len(inputResponse.MissingRequiredFields),
				"backfilled_from_database": true,
			}); err != nil {
				return err
			}
		}
	}
	if report, err := model.GetLatestProductScoreReport(product.UserId, product.Id); err == nil && report != nil {
		if ok, err := model.HasProductScoreChatMessageEvent(product.UserId, product.Id, conversationId, "score_report"); err != nil {
			return err
		} else if !ok {
			reportResponse := reportToResponse(report)
			if err := appendProductScoreConversationEvent(product, "score_report", buildProductScoreConversationContent(product, reportResponse), map[string]any{
				"report_id":                report.Id,
				"score_model":              report.ScoreModel,
				"weighted_score":           report.WeightedScore,
				"total_score":              report.TotalScore,
				"grade":                    report.Grade,
				"verdict":                  report.Verdict,
				"p0_status":                reportResponse.P0Status,
				"short_summary":            reportResponse.ShortSummary,
				"backfilled_from_database": true,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendProductScoreConversationEvent(product *model.ProductScoreProduct, eventType string, content string, metadata map[string]any) error {
	if product == nil {
		return nil
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}
	conversationId := ensureProductConversation(product)
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadata["event_type"] = eventType
	metadata["product_conversation_id"] = conversationId
	metadataJSON, err := marshalMap(metadata)
	if err != nil {
		return err
	}
	message := &model.ProductScoreChatMessage{
		UserId:                product.UserId,
		ProductId:             product.Id,
		ProductConversationId: conversationId,
		Role:                  "assistant",
		Content:               content,
		Metadata:              metadataJSON,
	}
	return model.CreateProductScoreChatMessage(message)
}

func buildProductCreatedConversationContent(product *model.ProductScoreProduct) string {
	parts := []string{
		fmt.Sprintf("已为产品「%s」创建独立 AI 选品会话。", product.Name),
		"后续 AI智能补全、AI评分报告和你的追问都会沉淀在这个会话里。",
	}
	context := strings.Join([]string{product.Platform, product.Category, product.TargetMarket}, " / ")
	context = strings.Trim(context, " /")
	if context != "" {
		parts = append(parts, "当前基础信息："+context)
	}
	return strings.Join(parts, "\n")
}

func buildProductInputConversationContent(product *model.ProductScoreProduct, input *dto.ProductScoreInputResponse) string {
	if input == nil {
		return ""
	}
	status := "仍需补充"
	if strings.TrimSpace(input.Status) == "ready" {
		status = "已可进入评分"
	}
	lines := []string{
		fmt.Sprintf("已完成「%s」的 AI智能补全。", product.Name),
		fmt.Sprintf("输入状态：%s，关键缺失字段：%d 个。", status, len(input.MissingRequiredFields)),
	}
	if strings.TrimSpace(input.AIDraftMarkdown) != "" {
		lines = append(lines, input.AIDraftMarkdown)
	}
	if len(input.MissingRequiredFields) > 0 {
		lines = append(lines, "仍需确认："+strings.Join(input.MissingRequiredFields, "、"))
	}
	return strings.Join(lines, "\n")
}

func buildProductScoreConversationContent(product *model.ProductScoreProduct, report *dto.ProductScoreReportResponse) string {
	if report == nil {
		return ""
	}
	score := report.WeightedScore
	if score == 0 {
		score = report.TotalScore
	}
	lines := []string{
		fmt.Sprintf("已完成「%s」的 AI评分。", product.Name),
		fmt.Sprintf("总分：%.1f，等级：%s，结论：%s，P0：%s。", score, firstNonEmpty(report.Grade, "-"), firstNonEmpty(report.Verdict, "-"), firstNonEmpty(report.P0Status, "-")),
	}
	if strings.TrimSpace(report.ShortSummary) != "" {
		lines = append(lines, "简评："+report.ShortSummary)
	} else if strings.TrimSpace(report.Summary) != "" {
		lines = append(lines, "简评："+compactProductScoreSummary(report.Summary, 60))
	}
	lines = append(lines, "你可以继续追问：为什么是这个分数、怎么优化、是否适合小批量测试、下一步采集哪些证据。")
	return strings.Join(lines, "\n")
}

func productToResponse(product *model.ProductScoreProduct) *dto.ProductScoreProductResponse {
	conversationId := ensureProductConversation(product)
	response := &dto.ProductScoreProductResponse{
		Id:                    product.Id,
		UserId:                product.UserId,
		ProductConversationId: conversationId,
		Name:                  product.Name,
		Description:           product.Description,
		SourceUrl:             product.SourceUrl,
		Url:                   product.Url,
		Platform:              product.Platform,
		Category:              product.Category,
		Brand:                 product.Brand,
		TargetMarket:          product.TargetMarket,
		Price:                 product.Price,
		Cost:                  product.Cost,
		Notes:                 product.Notes,
		Status:                product.Status,
		ImageUrl:              product.ImageUrl,
		ExtraInfo:             unmarshalMap(product.ExtraInfo),
		CreatedTime:           product.CreatedTime,
		UpdatedTime:           product.UpdatedTime,
	}
	if report, err := model.GetLatestProductScoreReport(product.UserId, product.Id); err == nil {
		response.TotalScore = report.TotalScore
		response.WeightedScore = report.WeightedScore
		response.Grade = report.Grade
		response.Verdict = report.Verdict
		response.RiskLevel = productScoreRiskLevel(report.Verdict)
		response.P0Status = productScoreP0Status(report.DimensionScores)
		response.AISummary = report.ShortSummary
		if response.AISummary == "" {
			response.AISummary = report.Summary
		}
		response.AISummary = compactProductScoreSummary(response.AISummary, 18)
		layerScores := layerScoresFromReport(report)
		if len(layerScores) > 0 {
			response.P0Score = layerScores["p0"].Normalized
			response.P1Score = layerScores["p1"].Normalized
			response.ExpansionScore = layerScores["expansion"].Normalized
			response.CapitalScore = layerScores["capital"].Normalized
			response.BlindspotScore = layerScores["blindspots"].Normalized
		}
	}
	return response
}

func reportToResponse(report *model.ProductScoreReport) *dto.ProductScoreReportResponse {
	var dimensionScores []dto.ProductScoreDimensionScore
	if report.DimensionScores != "" {
		_ = common.UnmarshalJsonStr(report.DimensionScores, &dimensionScores)
	}
	layerScores := layerScoresFromReport(report)
	profitModel := map[string]any{}
	if report.ProfitModel != "" {
		_ = common.UnmarshalJsonStr(report.ProfitModel, &profitModel)
	}
	machineResult := map[string]any{}
	if report.MachineResult != "" {
		_ = common.UnmarshalJsonStr(report.MachineResult, &machineResult)
	}
	return &dto.ProductScoreReportResponse{
		Id:              report.Id,
		UserId:          report.UserId,
		ProductId:       report.ProductId,
		Engine:          report.Engine,
		Model:           report.Model,
		ScoreModel:      report.ScoreModel,
		TotalScore:      report.TotalScore,
		WeightedScore:   report.WeightedScore,
		Grade:           report.Grade,
		Verdict:         report.Verdict,
		RiskLevel:       productScoreRiskLevel(report.Verdict),
		P0Status:        productScoreP0Status(report.DimensionScores),
		Summary:         report.Summary,
		ShortSummary:    report.ShortSummary,
		LayerScores:     layerScores,
		ProfitModel:     profitModel,
		MachineResult:   machineResult,
		DimensionScores: dimensionScores,
		ReportMarkdown:  report.ReportMarkdown,
		RawResponse:     report.RawResponse,
		CreatedTime:     report.CreatedTime,
		UpdatedTime:     report.UpdatedTime,
	}
}

func productScoreRiskLevel(verdict string) string {
	switch verdict {
	case "go":
		return "low"
	case "caution":
		return "medium"
	case "no_go":
		return "high"
	default:
		return "medium"
	}
}

func layerScoresFromReport(report *model.ProductScoreReport) map[string]dto.ProductScoreLayerScore {
	layerScores := map[string]dto.ProductScoreLayerScore{}
	if report.LayerScores != "" {
		_ = common.UnmarshalJsonStr(report.LayerScores, &layerScores)
	}
	if len(layerScores) > 0 || strings.TrimSpace(report.DimensionScores) == "" {
		return layerScores
	}
	var dimensionScores []dto.ProductScoreDimensionScore
	if err := common.UnmarshalJsonStr(report.DimensionScores, &dimensionScores); err != nil {
		return layerScores
	}
	return calculateLayerScores(dimensionScores)
}

func compactProductScoreSummary(summary string, maxRunes int) string {
	summary = strings.TrimSpace(summary)
	if summary == "" || maxRunes <= 0 {
		return summary
	}
	runes := []rune(summary)
	if len(runes) <= maxRunes {
		return summary
	}
	return string(runes[:maxRunes]) + "..."
}

func productScoreP0Status(dimensionScores string) string {
	if strings.TrimSpace(dimensionScores) == "" {
		return "pending"
	}
	var scores []dto.ProductScoreDimensionScore
	if err := common.UnmarshalJsonStr(dimensionScores, &scores); err != nil {
		return "pending"
	}
	for _, score := range scores {
		if score.VetoHit {
			return "failed"
		}
	}
	return "passed"
}

func messageToResponse(message *model.ProductScoreChatMessage) *dto.ProductScoreChatMessageResponse {
	return &dto.ProductScoreChatMessageResponse{
		Id:                    message.Id,
		UserId:                message.UserId,
		ProductId:             message.ProductId,
		ProductConversationId: message.ProductConversationId,
		Role:                  message.Role,
		Content:               message.Content,
		Metadata:              unmarshalMap(message.Metadata),
		CreatedTime:           message.CreatedTime,
		UpdatedTime:           message.UpdatedTime,
	}
}

func inputToResponse(input *model.ProductScoreInput) *dto.ProductScoreInputResponse {
	var missing []string
	if input.MissingRequiredFields != "" {
		_ = common.UnmarshalJsonStr(input.MissingRequiredFields, &missing)
	}
	return &dto.ProductScoreInputResponse{
		Id:                    input.Id,
		UserId:                input.UserId,
		ProductId:             input.ProductId,
		Data:                  unmarshalMap(input.Data),
		SourceStatuses:        unmarshalStringMap(input.SourceStatuses),
		MissingRequiredFields: missing,
		AIDraftMarkdown:       input.AIDraftMarkdown,
		Status:                input.Status,
		CreatedTime:           input.CreatedTime,
		UpdatedTime:           input.UpdatedTime,
	}
}

func buildDefaultProductScoreInput(product *model.ProductScoreProduct) *model.ProductScoreInput {
	data := map[string]any{
		"product": map[string]any{
			"raw_name":         product.Name,
			"standard_name_cn": product.Name,
			"category":         product.Category,
			"definition":       product.Description,
			"target_platform":  product.Platform,
			"target_country":   product.TargetMarket,
			"target_users":     []any{},
			"source_url":       firstNonEmpty(product.SourceUrl, product.Url),
			"image_url":        product.ImageUrl,
		},
		"pricing_cost": map[string]any{
			"selling_price": map[string]any{"value": product.Price, "currency": "USD", "source_status": sourceStatusFromPointer(product.Price)},
			"purchase_cost": map[string]any{"value": product.Cost, "currency": "USD", "source_status": sourceStatusFromPointer(product.Cost)},
		},
		"supply_chain":             map[string]any{},
		"logistics_compliance":     map[string]any{"required_certifications": []any{}},
		"ip_patent":                map[string]any{},
		"market_competition":       map[string]any{"substitutes": []any{}},
		"content_influencer":       map[string]any{"video_angles": []any{}, "first_3_second_hooks": []any{}, "suitable_influencers": []any{}},
		"user_business_assumption": map[string]any{},
	}
	sourceStatuses := map[string]string{
		"product.raw_name":         sourceStatusFromString(product.Name),
		"product.standard_name_cn": sourceStatusFromString(product.Name),
		"product.category":         sourceStatusFromString(product.Category),
		"product.definition":       sourceStatusFromString(product.Description),
		"product.target_platform":  sourceStatusFromString(product.Platform),
		"product.target_country":   sourceStatusFromString(product.TargetMarket),
		"product.source_url":       sourceStatusFromString(firstNonEmpty(product.SourceUrl, product.Url)),
		"product.image_url":        sourceStatusFromString(product.ImageUrl),
	}
	missing := detectMissingProductScoreInputFields(data)
	status := "draft"
	if len(missing) == 0 {
		status = "ready"
	}
	dataJSON, _ := marshalMap(data)
	sourceJSON, _ := marshalStringMap(sourceStatuses)
	missingJSON, _ := marshalStringSlice(missing)
	return &model.ProductScoreInput{
		UserId:                product.UserId,
		ProductId:             product.Id,
		Data:                  dataJSON,
		SourceStatuses:        sourceJSON,
		MissingRequiredFields: missingJSON,
		Status:                status,
	}
}

func mergeProductScoreInputData(sources ...map[string]any) map[string]any {
	merged := map[string]any{}
	if len(sources) > 0 {
		merged = deepCopyProductScoreMap(sources[0])
	}
	for i := 1; i < len(sources); i++ {
		deepMergeProductScoreInput(merged, sources[i], i == len(sources)-1)
	}
	return merged
}

func deepCopyProductScoreMap(source map[string]any) map[string]any {
	copied := map[string]any{}
	for key, value := range source {
		if nested, ok := value.(map[string]any); ok {
			copied[key] = deepCopyProductScoreMap(nested)
			continue
		}
		copied[key] = value
	}
	return copied
}

func deepMergeProductScoreInput(target map[string]any, source map[string]any, onlyFillMissing bool) {
	if source == nil {
		return
	}
	for key, value := range source {
		if sourceMap, ok := value.(map[string]any); ok {
			targetMap, _ := target[key].(map[string]any)
			if targetMap == nil {
				targetMap = map[string]any{}
				target[key] = targetMap
			}
			deepMergeProductScoreInput(targetMap, sourceMap, onlyFillMissing)
			continue
		}
		if onlyFillMissing {
			if current, ok := target[key]; ok && !isMissingInputValue(current) {
				continue
			}
		}
		target[key] = value
	}
}

func mergeProductScoreSourceStatuses(defaults, current, ai map[string]string, data map[string]any) map[string]string {
	merged := map[string]string{}
	for _, source := range []map[string]string{defaults, current, ai} {
		for key, value := range source {
			if strings.TrimSpace(value) != "" {
				merged[key] = value
			}
		}
	}
	for _, field := range productScoreInputFieldPaths {
		if _, ok := merged[field]; ok {
			continue
		}
		if value, ok := valueAtPath(data, field); ok && !isMissingInputValue(value) {
			merged[field] = "AI推断"
		}
	}
	return merged
}

func normalizeProductScoreInputData(data map[string]any) {
	for _, path := range []string{
		"user_business_assumption.first_batch_budget",
		"user_business_assumption.expected_payback_days",
		"supply_chain.moq",
		"supply_chain.sample_days",
		"supply_chain.production_days",
		"supply_chain.supplier_count",
		"market_competition.tiktok_video_count",
		"market_competition.tiktok_viral_views",
		"market_competition.amazon_monthly_sales_estimate",
		"market_competition.competitor_review_count",
		"market_competition.top_brand_count",
	} {
		value, ok := valueAtPath(data, path)
		if !ok {
			continue
		}
		if extracted, ok := extractInputValueNumber(value); ok {
			setValueAtPath(data, path, extracted)
		}
	}
}

func extractInputValueNumber(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case map[string]any:
		if inner, ok := typed["value"]; ok {
			return extractInputValueNumber(inner)
		}
	}
	return 0, false
}

func enrichProductScoreInputData(product *model.ProductScoreProduct, data map[string]any, statuses map[string]string) {
	name := strings.TrimSpace(product.Name)
	category := strings.TrimSpace(product.Category)
	platform := firstNonEmpty(product.Platform, "Amazon")
	market := firstNonEmpty(product.TargetMarket, "US")
	searchText := strings.ToLower(strings.Join([]string{name, category, product.Description, product.Notes}, " "))
	isBoardGame := containsAny(searchText, "board game", "棋盘", "桌游", "单词", "字母", "party game", "游戏")
	isToy := containsAny(searchText, "toy", "玩具", "儿童", "kids")
	isLight := containsAny(searchText, "轻小", "卡牌", "棋盘", "桌游", "手串", "饰品")

	setInputIfMissing(data, statuses, "product.raw_name", name, sourceStatusFromString(name))
	setInputIfMissing(data, statuses, "product.standard_name_cn", firstNonEmpty(category, name), "AI推断")
	if isBoardGame {
		setInputIfMissing(data, statuses, "product.standard_name_en", "Fast-paced word press board game", "AI推断")
		setInputIfMissing(data, statuses, "product.category", firstNonEmpty(category, "Board Games"), sourceStatusFromString(category))
		setInputIfMissing(data, statuses, "product.definition", "一款适合家庭聚会、亲子互动和派对场景的快节奏字母/单词按压桌游。", "AI推断")
		setInputIfMissing(data, statuses, "product.target_users", []any{"家庭用户", "亲子家庭", "派对游戏玩家", "桌游爱好者"}, "AI推断")
	} else {
		setInputIfMissing(data, statuses, "product.standard_name_en", name, "AI推断")
		setInputIfMissing(data, statuses, "product.category", category, sourceStatusFromString(category))
		setInputIfMissing(data, statuses, "product.definition", fmt.Sprintf("%s 类跨境电商候选产品，用于初步选品评分。", firstNonEmpty(category, name, "该产品")), "AI推断")
		setInputIfMissing(data, statuses, "product.target_users", []any{"目标平台用户", "礼品购买者", "兴趣消费人群"}, "AI推断")
	}
	setInputIfMissing(data, statuses, "product.target_platform", platform, sourceStatusFromString(product.Platform))
	setInputIfMissing(data, statuses, "product.target_country", market, sourceStatusFromString(product.TargetMarket))
	setInputIfMissing(data, statuses, "product.source_url", firstNonEmpty(product.SourceUrl, product.Url), sourceStatusFromString(firstNonEmpty(product.SourceUrl, product.Url)))
	setInputIfMissing(data, statuses, "product.image_url", product.ImageUrl, sourceStatusFromString(product.ImageUrl))

	sellingPrice := 24.99
	purchaseCost := 5.2
	weightKg := 0.35
	firstLeg := 1.2
	lastMile := 4.8
	if isBoardGame {
		sellingPrice = 19.99
		purchaseCost = 3.8
		weightKg = 0.42
		firstLeg = 0.9
		lastMile = 4.2
	}
	if isLight {
		weightKg = 0.25
		firstLeg = 0.65
	}
	setInputIfMissing(data, statuses, "pricing_cost.selling_price.value", sellingPrice, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.selling_price.currency", "USD", "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.purchase_cost.value", purchaseCost, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.purchase_cost.currency", "USD", "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.weight_kg.value", weightKg, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.package_size_cm.length", 22, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.package_size_cm.width", 18, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.package_size_cm.height", 5, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.first_leg_shipping.value", firstLeg, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.first_leg_shipping.currency", "USD", "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.last_mile_shipping.value", lastMile, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.last_mile_shipping.currency", "USD", "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.platform_commission_rate.value", 0.15, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.payment_fee_rate.value", 0.03, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.acos.value", 0.25, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.return_rate.value", 0.06, "AI推断")
	setInputIfMissing(data, statuses, "pricing_cost.other_cost.value", 0.8, "AI推断")

	setInputIfMissing(data, statuses, "supply_chain.supplier_count", 5, "AI推断")
	setInputIfMissing(data, statuses, "supply_chain.moq", 100, "AI推断")
	setInputIfMissing(data, statuses, "supply_chain.sample_days", 3, "AI推断")
	setInputIfMissing(data, statuses, "supply_chain.production_days", 10, "AI推断")
	setInputIfMissing(data, statuses, "supply_chain.in_stock", true, "待用户确认")
	setInputIfMissing(data, statuses, "supply_chain.customizable", true, "AI推断")
	setInputIfMissing(data, statuses, "supply_chain.backup_supplier", true, "AI推断")

	setInputIfMissing(data, statuses, "logistics_compliance.has_battery", false, "AI推断")
	setInputIfMissing(data, statuses, "logistics_compliance.has_liquid", false, "AI推断")
	setInputIfMissing(data, statuses, "logistics_compliance.has_powder", false, "AI推断")
	setInputIfMissing(data, statuses, "logistics_compliance.has_magnet", false, "AI推断")
	setInputIfMissing(data, statuses, "logistics_compliance.food_contact", false, "AI推断")
	setInputIfMissing(data, statuses, "logistics_compliance.children_related", isToy || isBoardGame, "待用户确认")
	setInputIfMissing(data, statuses, "logistics_compliance.electronics", false, "AI推断")
	certifications := []any{"Amazon品类合规要求待确认"}
	if isToy || isBoardGame {
		certifications = []any{"CPC/儿童产品证书（如面向儿童销售）", "ASTM F963（如归类为玩具）", "Amazon品类合规要求待确认"}
	}
	setInputIfMissing(data, statuses, "logistics_compliance.required_certifications", certifications, "AI推断")
	setInputIfMissing(data, statuses, "logistics_compliance.supplier_can_provide_certifications", false, "待用户确认")
	setInputIfMissing(data, statuses, "logistics_compliance.platform_restriction_checked", false, "待用户确认")
	setInputIfMissing(data, statuses, "logistics_compliance.special_logistics_requirement", "按普货/玩具类目先做初筛，最终以货代和平台合规审核为准。", "AI推断")

	setInputIfMissing(data, statuses, "ip_patent.has_brand_or_ip_element", false, "AI推断")
	setInputIfMissing(data, statuses, "ip_patent.similar_to_known_brand", false, "AI推断")
	setInputIfMissing(data, statuses, "ip_patent.trademark_patent_checked", false, "待用户确认")
	setInputIfMissing(data, statuses, "ip_patent.authorization_available", false, "待用户确认")
	setInputIfMissing(data, statuses, "ip_patent.design_or_print_risk", "需确认外观结构、卡面图案、字母玩法和包装文案是否涉及现有品牌/IP或外观专利。", "AI推断")

	setInputIfMissing(data, statuses, "market_competition.tiktok_video_count", 5000, "AI推断")
	setInputIfMissing(data, statuses, "market_competition.tiktok_viral_views", 1000000, "AI推断")
	setInputIfMissing(data, statuses, "market_competition.amazon_monthly_sales_estimate", 800, "AI推断")
	setInputIfMissing(data, statuses, "market_competition.competitor_price_range", "$14.99-$29.99", "AI推断")
	setInputIfMissing(data, statuses, "market_competition.competitor_review_count", 300, "AI推断")
	setInputIfMissing(data, statuses, "market_competition.top_brand_count", 5, "AI推断")
	setInputIfMissing(data, statuses, "market_competition.google_trends", "派对/亲子/桌游需求偏稳定，节假日和礼品季可能上升。", "AI推断")
	setInputIfMissing(data, statuses, "market_competition.substitutes", []any{"UNO/卡牌游戏", "Boggle/拼词游戏", "派对桌游", "亲子益智玩具"}, "AI推断")

	setInputIfMissing(data, statuses, "content_influencer.video_angles", []any{"限时拼词挑战", "亲子对战", "朋友聚会惩罚局", "开箱试玩"}, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.first_3_second_hooks", []any{"10秒内你能拼出几个单词？", "家庭聚会最容易吵起来的小游戏", "输了的人接受惩罚"}, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.has_visual_change", true, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.has_before_after", false, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.has_demo", true, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.has_asmr_or_satisfying", true, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.has_novelty", true, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.suitable_influencers", []any{"亲子博主", "桌游/玩具测评达人", "家庭生活达人", "派对娱乐达人"}, "AI推断")
	setInputIfMissing(data, statuses, "content_influencer.influencer_cost_estimate", "$50-$300/条短视频，需按达人量级确认", "AI推断")

	setInputIfMissing(data, statuses, "user_business_assumption.reason_to_choose", "产品具备聚会互动和短视频演示属性，适合做低客单价冲动消费测试。", "AI推断")
	setInputIfMissing(data, statuses, "user_business_assumption.main_concern", "主要风险是同质化竞争、儿童玩具合规、IP/外观专利、广告获客成本和评价积累周期。", "AI推断")
	setInputIfMissing(data, statuses, "user_business_assumption.first_batch_budget", 800, "AI推断")
	setInputIfMissing(data, statuses, "user_business_assumption.expected_payback_days", 45, "AI推断")
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func setInputIfMissing(data map[string]any, statuses map[string]string, path string, value any, status string) {
	if isMissingInputValue(value) {
		return
	}
	if current, ok := valueAtPath(data, path); ok && !isMissingInputValue(current) {
		return
	}
	setValueAtPath(data, path, value)
	if strings.TrimSpace(status) == "" {
		status = "AI推断"
	}
	statuses[path] = status
}

func setValueAtPath(data map[string]any, path string, value any) {
	current := data
	parts := strings.Split(path, ".")
	for index, part := range parts {
		if index == len(parts)-1 {
			current[part] = value
			return
		}
		next, _ := current[part].(map[string]any)
		if next == nil {
			next = map[string]any{}
			current[part] = next
		}
		current = next
	}
}

func detectMissingProductScoreInputFields(data map[string]any) []string {
	missing := make([]string, 0)
	for _, field := range productScoreRequiredInputFields {
		value, ok := valueAtPath(data, field)
		if !ok || isMissingInputValue(value) {
			missing = append(missing, field)
		}
	}
	return missing
}

func valueAtPath(data map[string]any, path string) (any, bool) {
	var current any = data
	for _, part := range strings.Split(path, ".") {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = obj[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func isMissingInputValue(value any) bool {
	if value == nil {
		return true
	}
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed) == ""
	case []any:
		return len(typed) == 0
	case []string:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	default:
		return false
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func sourceStatusFromString(value string) string {
	if strings.TrimSpace(value) == "" {
		return "待补充"
	}
	return "用户提供"
}

func sourceStatusFromPointer(value *float64) string {
	if value == nil {
		return "待补充"
	}
	return "用户提供"
}

func extractProductScoreJSON(content string) string {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	}
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start >= 0 && end > start {
		return content[start : end+1]
	}
	return content
}

func marshalMap(value map[string]any) (string, error) {
	if value == nil {
		return "", nil
	}
	data, err := common.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalMap(value string) map[string]any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	result := map[string]any{}
	if err := common.UnmarshalJsonStr(value, &result); err != nil {
		return nil
	}
	return result
}

func marshalStringMap(value map[string]string) (string, error) {
	if value == nil {
		return "", nil
	}
	data, err := common.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalStringMap(value string) map[string]string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	result := map[string]string{}
	if err := common.UnmarshalJsonStr(value, &result); err != nil {
		return nil
	}
	return result
}

func marshalStringSlice(value []string) (string, error) {
	if value == nil {
		return "", nil
	}
	data, err := common.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalStringSlice(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	result := []string{}
	if err := common.UnmarshalJsonStr(value, &result); err != nil {
		return nil
	}
	return result
}

func scoreProductDeterministic(product *model.ProductScoreProduct, scoreModel string) dto.ProductScoreResult {
	dimensions := ListProductScoreDimensions()
	seed := productSeed(product)
	scores := make([]dto.ProductScoreDimensionScore, 0, len(dimensions))
	for _, dimension := range dimensions {
		score := deterministicScore(seed, dimension.Key)
		scores = append(scores, dto.ProductScoreDimensionScore{
			Key:        dimension.Key,
			Index:      dimension.Index,
			Name:       dimension.Name,
			Category:   dimension.Category,
			Layer:      dimension.Layer,
			Weight:     dimension.Weight,
			Score:      score,
			Reason:     buildScoreReason(score, dimension.Name, product),
			Evidence:   buildScoreEvidence(product),
			Suggestion: buildScoreSuggestion(score, dimension.Name),
			Risk:       buildScoreRisk(score, dimension.Name),
			IsVeto:     dimension.IsVeto,
			VetoHit:    dimension.IsVeto && score < 60,
			Confidence: deterministicConfidence(seed, dimension.Key),
		})
	}
	weighted := calculateWeightedScore(scores)
	summary := buildProductScoreSummary(product, scores)
	return dto.ProductScoreResult{
		Engine:          "mock",
		Model:           scoreModel,
		TotalScore:      roundScore(averageScore(scores)),
		WeightedScore:   weighted,
		Grade:           scoreGrade(weighted),
		Verdict:         scoreVerdict(weighted, hasVetoHit(scores)),
		Summary:         summary,
		DimensionScores: scores,
		ReportMarkdown:  buildProductScoreMarkdown(product, scores, summary),
	}
}

func productSeed(product *model.ProductScoreProduct) string {
	return strings.Join([]string{
		product.Name,
		product.Description,
		product.SourceUrl,
		product.Url,
		product.Platform,
		product.Category,
		product.Brand,
		product.TargetMarket,
		product.Notes,
		product.ExtraInfo,
	}, "|")
}

func deterministicScore(seed string, key string) float64 {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(seed + "::" + key))
	raw := hash.Sum32()
	score := 45 + float64(raw%5100)/100
	return roundScore(score)
}

func deterministicConfidence(seed string, key string) string {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte("confidence::" + seed + "::" + key))
	switch hash.Sum32() % 3 {
	case 0:
		return "low"
	case 1:
		return "medium"
	default:
		return "high"
	}
}

func averageScore(scores []dto.ProductScoreDimensionScore) float64 {
	if len(scores) == 0 {
		return 0
	}
	var total float64
	for _, score := range scores {
		total += score.Score
	}
	return total / float64(len(scores))
}

func calculateWeightedScore(scores []dto.ProductScoreDimensionScore) float64 {
	if len(scores) == 0 {
		return 0
	}
	var weightedScore float64
	var totalWeight float64
	for _, score := range scores {
		weight := score.Weight
		if weight <= 0 {
			weight = 1
		}
		weightedScore += score.Score * weight
		totalWeight += weight
	}
	if totalWeight == 0 {
		return 0
	}
	return roundScore(weightedScore / totalWeight)
}

func calculateRawTotal(scores []dto.ProductScoreDimensionScore) float64 {
	var total float64
	for _, score := range scores {
		total += score.Score / 20
	}
	return roundScore(total)
}

func calculateLayerScores(scores []dto.ProductScoreDimensionScore) map[string]dto.ProductScoreLayerScore {
	layerScores := map[string]dto.ProductScoreLayerScore{}
	for key, meta := range productScoreLayerMeta {
		layerScores[key] = meta
	}
	for _, score := range scores {
		layerKey := productScoreLayerKey(score.Layer)
		meta := layerScores[layerKey]
		meta.Score += score.Score / 20
		layerScores[layerKey] = meta
	}
	for key, layer := range layerScores {
		if layer.Max > 0 {
			layer.Normalized = roundScore(layer.Score / layer.Max * 100)
		}
		layer.Contribution = roundScore(layer.Normalized * layer.Weight)
		layer.Score = roundScore(layer.Score)
		layerScores[key] = layer
	}
	return layerScores
}

func productScoreLayerKey(layer string) string {
	layer = strings.TrimSpace(layer)
	if value, ok := productScoreLayerAliases[layer]; ok {
		return value
	}
	lower := strings.ToLower(layer)
	switch {
	case strings.Contains(lower, "p0"):
		return "p0"
	case strings.Contains(lower, "p1"):
		return "p1"
	case strings.Contains(lower, "capital"):
		return "capital"
	case strings.Contains(lower, "blind"):
		return "blindspots"
	default:
		return "expansion"
	}
}

func hasVetoHit(scores []dto.ProductScoreDimensionScore) bool {
	for _, score := range scores {
		if score.VetoHit {
			return true
		}
	}
	return false
}

func roundScore(value float64) float64 {
	return math.Round(value*100) / 100
}

func scoreGrade(score float64) string {
	switch {
	case score >= 85:
		return "A"
	case score >= 72:
		return "B"
	case score >= 60:
		return "C"
	default:
		return "D"
	}
}

func scoreVerdict(score float64, vetoHit bool) string {
	if vetoHit || score < 60 {
		return "no_go"
	}
	if score < 75 {
		return "caution"
	}
	return "go"
}

func buildProductScoreShortSummary(score float64, verdict string, vetoHit bool) string {
	if vetoHit || verdict == "no_go" {
		return "高风险暂停"
	}
	if score >= 95 {
		return "全力推进"
	}
	if score >= 75 {
		return "可以推进"
	}
	if score >= 60 {
		return "小测验证"
	}
	return "重评放弃"
}

func buildFallbackProfitModel(product *model.ProductScoreProduct) map[string]any {
	result := map[string]any{}
	if product.Price != nil {
		result["selling_price"] = *product.Price
	}
	if product.Cost != nil {
		result["purchase_cost"] = *product.Cost
	}
	if product.Price != nil && product.Cost != nil && *product.Price > 0 {
		grossMargin := (*product.Price - *product.Cost) / *product.Price * 100
		result["gross_margin_rate"] = roundScore(grossMargin)
	}
	return result
}

func buildMachineProductScoreResult(product *model.ProductScoreProduct, result dto.ProductScoreResult) map[string]any {
	return map[string]any{
		"stage":           "scoring_completed",
		"product_name":    product.Name,
		"target_platform": product.Platform,
		"target_country":  product.TargetMarket,
		"decision":        result.Verdict,
		"score": map[string]any{
			"raw_total":      result.RawTotal,
			"raw_max":        140,
			"weighted_total": result.WeightedScore,
			"weighted_max":   100,
			"level":          result.Grade,
		},
		"layer_scores":     result.LayerScores,
		"profit_model":     result.ProfitModel,
		"dimension_scores": result.DimensionScores,
	}
}

func buildScoreReason(score float64, dimensionName string, product *model.ProductScoreProduct) string {
	if score >= 80 {
		return fmt.Sprintf("%s looks strong for %s based on the current product brief.", dimensionName, product.Name)
	}
	if score >= 65 {
		return fmt.Sprintf("%s is workable, but the product brief leaves room for sharper proof.", dimensionName)
	}
	return fmt.Sprintf("%s needs more evidence before it can be treated as a strength.", dimensionName)
}

func buildScoreEvidence(product *model.ProductScoreProduct) string {
	signals := make([]string, 0, 4)
	if product.TargetMarket != "" {
		signals = append(signals, "target market: "+product.TargetMarket)
	}
	if product.Category != "" {
		signals = append(signals, "category: "+product.Category)
	}
	if product.Platform != "" {
		signals = append(signals, "platform: "+product.Platform)
	}
	if product.Brand != "" {
		signals = append(signals, "brand: "+product.Brand)
	}
	if len(signals) == 0 {
		return "Only the product name and description were available."
	}
	return strings.Join(signals, "; ")
}

func buildScoreSuggestion(score float64, dimensionName string) string {
	if score >= 80 {
		return "Preserve the current advantage and add proof points that make it easier to trust."
	}
	if score >= 65 {
		return "Clarify the strongest claim and test it with a small, concrete customer segment."
	}
	return fmt.Sprintf("Add specific evidence for %s before scaling acquisition or spending.", dimensionName)
}

func buildScoreRisk(score float64, dimensionName string) string {
	if score >= 75 {
		return "No immediate blocking risk from the available brief."
	}
	return fmt.Sprintf("%s may become a bottleneck if the team scales before validation.", dimensionName)
}

func buildProductScoreSummary(product *model.ProductScoreProduct, scores []dto.ProductScoreDimensionScore) string {
	total := calculateWeightedScore(scores)
	return fmt.Sprintf("%s currently scores %.2f/100 across the ProductScore MVP rubric.", product.Name, total)
}

func buildProductScoreMarkdown(product *model.ProductScoreProduct, scores []dto.ProductScoreDimensionScore, summary string) string {
	totalScore := calculateWeightedScore(scores)
	top, bottom := pickScoreExtremes(scores)
	var builder strings.Builder
	builder.WriteString("# ProductScore Report\n\n")
	builder.WriteString(fmt.Sprintf("Product: %s\n\n", product.Name))
	builder.WriteString(fmt.Sprintf("Overall score: %.2f / 100\n\n", totalScore))
	builder.WriteString(summary + "\n\n")
	if top.Name != "" {
		builder.WriteString(fmt.Sprintf("Strongest signal: %s (%.2f).\n\n", top.Name, top.Score))
	}
	if bottom.Name != "" {
		builder.WriteString(fmt.Sprintf("Highest-priority improvement: %s (%.2f).\n\n", bottom.Name, bottom.Score))
	}
	builder.WriteString("## Dimension Highlights\n\n")
	for _, score := range scores {
		builder.WriteString(fmt.Sprintf("- %s: %.2f - %s\n", score.Name, score.Score, score.Suggestion))
	}
	return builder.String()
}

func pickScoreExtremes(scores []dto.ProductScoreDimensionScore) (dto.ProductScoreDimensionScore, dto.ProductScoreDimensionScore) {
	if len(scores) == 0 {
		return dto.ProductScoreDimensionScore{}, dto.ProductScoreDimensionScore{}
	}
	top := scores[0]
	bottom := scores[0]
	for _, score := range scores[1:] {
		if score.Score > top.Score {
			top = score
		}
		if score.Score < bottom.Score {
			bottom = score
		}
	}
	return top, bottom
}
