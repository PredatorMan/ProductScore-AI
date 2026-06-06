package dto

type ProductScoreDimension struct {
	Id          int      `json:"id"`
	Key         string   `json:"key"`
	Index       int      `json:"index"`
	Name        string   `json:"name"`
	EnglishName string   `json:"english_name"`
	Category    string   `json:"category"`
	Layer       string   `json:"layer"`
	Description string   `json:"description"`
	Weight      float64  `json:"weight"`
	IsVeto      bool     `json:"is_veto"`
	Question    string   `json:"question"`
	Rubric      []string `json:"rubric"`
	Sort        int      `json:"sort"`
}

type ProductScoreDimensionResponse = ProductScoreDimension

type ProductScoreProductRequest struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	SourceUrl    string         `json:"source_url"`
	Url          string         `json:"url"`
	Platform     string         `json:"platform"`
	Category     string         `json:"category"`
	Brand        string         `json:"brand"`
	TargetMarket string         `json:"target_market"`
	Price        *float64       `json:"price,omitempty"`
	Cost         *float64       `json:"cost,omitempty"`
	Notes        string         `json:"notes"`
	Status       string         `json:"status"`
	ImageUrl     string         `json:"image_url"`
	ExtraInfo    map[string]any `json:"extra_info,omitempty"`
}

type ProductScoreProductCreateRequest = ProductScoreProductRequest

type ProductScoreProductUpdateRequest struct {
	Name         *string        `json:"name,omitempty"`
	Description  *string        `json:"description,omitempty"`
	SourceUrl    *string        `json:"source_url,omitempty"`
	Url          *string        `json:"url,omitempty"`
	Platform     *string        `json:"platform,omitempty"`
	Category     *string        `json:"category,omitempty"`
	Brand        *string        `json:"brand,omitempty"`
	TargetMarket *string        `json:"target_market,omitempty"`
	Price        *float64       `json:"price,omitempty"`
	Cost         *float64       `json:"cost,omitempty"`
	Notes        *string        `json:"notes,omitempty"`
	Status       *string        `json:"status,omitempty"`
	ImageUrl     *string        `json:"image_url,omitempty"`
	ExtraInfo    map[string]any `json:"extra_info,omitempty"`
}

type ProductScoreProductResponse struct {
	Id                    int            `json:"id"`
	UserId                int            `json:"user_id"`
	ProductConversationId string         `json:"product_conversation_id"`
	Name                  string         `json:"name"`
	Description           string         `json:"description"`
	SourceUrl             string         `json:"source_url"`
	Url                   string         `json:"url"`
	Platform              string         `json:"platform"`
	Category              string         `json:"category"`
	Brand                 string         `json:"brand"`
	TargetMarket          string         `json:"target_market"`
	Price                 *float64       `json:"price,omitempty"`
	Cost                  *float64       `json:"cost,omitempty"`
	Notes                 string         `json:"notes"`
	Status                string         `json:"status"`
	ImageUrl              string         `json:"image_url"`
	ExtraInfo             map[string]any `json:"extra_info,omitempty"`
	TotalScore            float64        `json:"total_score,omitempty"`
	WeightedScore         float64        `json:"weighted_score,omitempty"`
	Grade                 string         `json:"grade,omitempty"`
	Verdict               string         `json:"verdict,omitempty"`
	RiskLevel             string         `json:"risk_level,omitempty"`
	P0Status              string         `json:"p0_status,omitempty"`
	P0Score               float64        `json:"p0_score,omitempty"`
	P1Score               float64        `json:"p1_score,omitempty"`
	ExpansionScore        float64        `json:"expansion_score,omitempty"`
	CapitalScore          float64        `json:"capital_score,omitempty"`
	BlindspotScore        float64        `json:"blindspot_score,omitempty"`
	AISummary             string         `json:"ai_summary,omitempty"`
	CreatedTime           int64          `json:"created_time"`
	UpdatedTime           int64          `json:"updated_time"`
}

type ProductScoreInputRequest struct {
	Data                  map[string]any    `json:"data,omitempty"`
	SourceStatuses        map[string]string `json:"source_statuses,omitempty"`
	MissingRequiredFields []string          `json:"missing_required_fields,omitempty"`
	AIDraftMarkdown       string            `json:"ai_draft_markdown,omitempty"`
	Status                string            `json:"status,omitempty"`
}

type ProductScoreInputResponse struct {
	Id                    int               `json:"id"`
	UserId                int               `json:"user_id"`
	ProductId             int               `json:"product_id"`
	Data                  map[string]any    `json:"data,omitempty"`
	SourceStatuses        map[string]string `json:"source_statuses,omitempty"`
	MissingRequiredFields []string          `json:"missing_required_fields,omitempty"`
	AIDraftMarkdown       string            `json:"ai_draft_markdown,omitempty"`
	Status                string            `json:"status"`
	CreatedTime           int64             `json:"created_time"`
	UpdatedTime           int64             `json:"updated_time"`
}

type ProductScoreInputAIRequest struct {
	Model   string `json:"model"`
	Content string `json:"content"`
}

type ProductScoreScoreRequest struct {
	Model string `json:"model"`
}

type ProductScoreRequest struct {
	Model      string `json:"model"`
	ScoreModel string `json:"score_model"`
}

type ProductScoreDimensionScore struct {
	Key        string  `json:"key"`
	Index      int     `json:"index"`
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Layer      string  `json:"layer"`
	Score      float64 `json:"score"`
	Weight     float64 `json:"weight"`
	Reason     string  `json:"reason"`
	Evidence   string  `json:"evidence"`
	Suggestion string  `json:"suggestion"`
	Risk       string  `json:"risk"`
	IsVeto     bool    `json:"is_veto"`
	VetoHit    bool    `json:"veto_hit"`
	Confidence string  `json:"confidence"`
}

type ProductScoreLayerScore struct {
	Score        float64 `json:"score"`
	Max          float64 `json:"max"`
	Normalized   float64 `json:"normalized"`
	Weight       float64 `json:"weight"`
	Contribution float64 `json:"contribution"`
}

type ProductScoreResult struct {
	Engine          string                            `json:"engine"`
	Model           string                            `json:"model"`
	RawTotal        float64                           `json:"raw_total,omitempty"`
	TotalScore      float64                           `json:"total_score"`
	WeightedScore   float64                           `json:"weighted_score"`
	Grade           string                            `json:"grade"`
	Verdict         string                            `json:"verdict"`
	RiskLevel       string                            `json:"risk_level,omitempty"`
	P0Status        string                            `json:"p0_status,omitempty"`
	Summary         string                            `json:"summary"`
	ShortSummary    string                            `json:"short_summary,omitempty"`
	LayerScores     map[string]ProductScoreLayerScore `json:"layer_scores,omitempty"`
	ProfitModel     map[string]any                    `json:"profit_model,omitempty"`
	MachineResult   map[string]any                    `json:"machine_result,omitempty"`
	DimensionScores []ProductScoreDimensionScore      `json:"dimension_scores"`
	ReportMarkdown  string                            `json:"report_markdown"`
	RawResponse     string                            `json:"raw_response,omitempty"`
}

type ProductScoreReportResponse struct {
	Id              int                               `json:"id"`
	UserId          int                               `json:"user_id"`
	ProductId       int                               `json:"product_id"`
	Engine          string                            `json:"engine"`
	Model           string                            `json:"model"`
	ScoreModel      string                            `json:"score_model"`
	TotalScore      float64                           `json:"total_score"`
	WeightedScore   float64                           `json:"weighted_score"`
	Grade           string                            `json:"grade"`
	Verdict         string                            `json:"verdict"`
	RiskLevel       string                            `json:"risk_level,omitempty"`
	P0Status        string                            `json:"p0_status,omitempty"`
	Summary         string                            `json:"summary"`
	ShortSummary    string                            `json:"short_summary,omitempty"`
	LayerScores     map[string]ProductScoreLayerScore `json:"layer_scores,omitempty"`
	ProfitModel     map[string]any                    `json:"profit_model,omitempty"`
	MachineResult   map[string]any                    `json:"machine_result,omitempty"`
	DimensionScores []ProductScoreDimensionScore      `json:"dimension_scores"`
	ReportMarkdown  string                            `json:"report_markdown"`
	RawResponse     string                            `json:"raw_response,omitempty"`
	CreatedTime     int64                             `json:"created_time"`
	UpdatedTime     int64                             `json:"updated_time"`
}

type ProductScoreMessageRequest struct {
	Model    string         `json:"model,omitempty"`
	Role     string         `json:"role"`
	Content  string         `json:"content" binding:"required"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type ProductScoreChatMessageCreateRequest = ProductScoreMessageRequest

type ProductScoreChatMessageResponse struct {
	Id                    int            `json:"id"`
	UserId                int            `json:"user_id"`
	ProductId             int            `json:"product_id"`
	ProductConversationId string         `json:"product_conversation_id"`
	Role                  string         `json:"role"`
	Content               string         `json:"content"`
	Metadata              map[string]any `json:"metadata,omitempty"`
	CreatedTime           int64          `json:"created_time"`
	UpdatedTime           int64          `json:"updated_time"`
}
