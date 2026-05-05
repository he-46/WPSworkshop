package service

import (
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"english-learning/src/model"
	"english-learning/src/utils"
)

var (
	ErrWordNotFound = errors.New("word not found")
)

// WordResponse represents the response body for word operations.
type WordResponse struct {
	ID         uint     `json:"id"`
	UserID     uint     `json:"user_id"`
	Word       string   `json:"word"`
	Definition string   `json:"definition"`
	Examples   []string `json:"examples,omitempty"`
	AIProvider string   `json:"ai_provider,omitempty"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
}

// WordListResponse represents a paginated list of words.
type WordListResponse struct {
	Words    []WordResponse `json:"words"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// CreateWordRequest represents the request body for creating a word.
type CreateWordRequest struct {
	Word       string   `json:"word" binding:"required"`
	Definition string   `json:"definition" binding:"required"`
	Examples   []string `json:"examples"`
	AIProvider string   `json:"ai_provider"`
}

// FindWordByUserAndWord checks if a word already exists in the database for a given user.
func FindWordByUserAndWord(userID uint, word string) (*WordResponse, error) {
	db := utils.GetDB()

	var wordModel model.Word
	result := db.Where("user_id = ? AND word = ?", userID, word).First(&wordModel)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrWordNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}

	return modelToWordResponse(&wordModel), nil
}

// CreateWord saves a new word to the database.
func CreateWord(userID uint, req *CreateWordRequest) (*WordResponse, error) {
	db := utils.GetDB()

	// Convert examples slice to JSON string
	examplesJSON := "[]"
	if len(req.Examples) > 0 {
		data, err := json.Marshal(req.Examples)
		if err == nil {
			examplesJSON = string(data)
		}
	}

	wordModel := model.Word{
		UserID:     userID,
		Word:       req.Word,
		Definition: req.Definition,
		Examples:   examplesJSON,
		AIProvider: req.AIProvider,
	}

	if err := db.Create(&wordModel).Error; err != nil {
		return nil, err
	}

	return modelToWordResponse(&wordModel), nil
}

// GetWords retrieves a paginated list of words for a given user.
func GetWords(userID uint, page int, pageSize int) (*WordListResponse, error) {
	db := utils.GetDB()

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var total int64
	var words []model.Word

	query := db.Model(&model.Word{}).Where("user_id = ?", userID)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Fetch paginated results
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&words).Error; err != nil {
		return nil, err
	}

	// Convert to response
	wordResponses := make([]WordResponse, 0, len(words))
	for _, w := range words {
		wordResponses = append(wordResponses, *modelToWordResponse(&w))
	}

	return &WordListResponse{
		Words:    wordResponses,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// DeleteWord performs a soft delete on a word.
func DeleteWord(userID uint, wordID uint) error {
	db := utils.GetDB()

	result := db.Where("id = ? AND user_id = ?", wordID, userID).Delete(&model.Word{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrWordNotFound
	}

	return nil
}

// modelToWordResponse converts a model.Word to a WordResponse.
func modelToWordResponse(w *model.Word) *WordResponse {
	// Parse examples JSON string to []string
	var examples []string
	if w.Examples != "" {
		if err := json.Unmarshal([]byte(w.Examples), &examples); err != nil {
			examples = nil
		}
	}

	return &WordResponse{
		ID:         w.ID,
		UserID:     w.UserID,
		Word:       w.Word,
		Definition: w.Definition,
		Examples:   examples,
		AIProvider: w.AIProvider,
		CreatedAt:  w.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:  w.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
