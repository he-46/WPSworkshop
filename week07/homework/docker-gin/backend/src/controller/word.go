package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"english-learning/src/service"
)

// QueryWord handles word lookup.
// Logic:
//  1. First check the database for the word.
//  2. If found, return it directly.
//  3. If not found, call AI to get the definition and examples.
//  4. Return the AI result to the frontend WITHOUT saving to database.
//     Saving is handled by a separate SaveWord endpoint.
//
// GET /api/words/query?word=xxx&provider=deepseek
func QueryWord(c *gin.Context) {
	word := c.Query("word")
	if word == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Word parameter is required",
		})
		return
	}

	provider := c.Query("provider")
	if provider == "" {
		provider = "deepseek"
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Step 1: Check database first
	existingWord, err := service.FindWordByUserAndWord(userID.(uint), word)
	if err == nil && existingWord != nil {
		// Word found in database, return it directly
		c.JSON(http.StatusOK, gin.H{
			"source": "database",
			"data":   existingWord,
		})
		return
	}

	// Step 2: Word not found in database, call AI
	aiResult, err := service.CallAI(word, provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to query word: " + err.Error(),
		})
		return
	}

	// Step 3: Return AI result WITHOUT saving to database
	c.JSON(http.StatusOK, gin.H{
		"source": "ai",
		"data":   aiResult,
	})
}

// SaveWord saves a word to the database.
// POST /api/words
func SaveWord(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	var req service.CreateWordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request: " + err.Error(),
		})
		return
	}

	// Check if word already exists for this user
	existingWord, err := service.FindWordByUserAndWord(userID.(uint), req.Word)
	if err == nil && existingWord != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Word already exists",
			"data":  existingWord,
		})
		return
	}

	wordResp, err := service.CreateWord(userID.(uint), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save word: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Word saved successfully",
		"data":    wordResp,
	})
}

// ListWords returns a paginated list of words for the authenticated user.
// GET /api/words?page=1&page_size=10
func ListWords(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		page = 1
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		pageSize = 10
	}

	wordList, err := service.GetWords(userID.(uint), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list words: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, wordList)
}

// DeleteWord soft-deletes a word by ID.
// DELETE /api/words/:id
func DeleteWord(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	idStr := c.Param("id")
	wordID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid word ID",
		})
		return
	}

	if err := service.DeleteWord(userID.(uint), uint(wordID)); err != nil {
		if err == service.ErrWordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Word not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete word: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Word deleted successfully",
	})
}
