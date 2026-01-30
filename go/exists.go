package diccionario

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ExistsResponse is the response sent back for the exists endpoint.
type ExistsResponse struct {
	// Exists is true if the word exists; otherwise, false.
	Exists bool `json:"exists"`
}

// WordExists returns true if the word exists in the word list.
// It performs case insensitive matching to the words in the wordlist.
func (s *Server) WordExists(c *gin.Context) {
	word := c.Param("word")

	// check if the word is only alphabetic
	if len(word) == 0 {
		c.String(http.StatusBadRequest, "word parameter is required")
		return
	}

	exists, err := s.w.Exists(word)
	if err != nil {
		// Internal server error and dont pass the wordlist to the client
		c.String(http.StatusInternalServerError, "Internal server error")
		return
	}

	resp := ExistsResponse{Exists: exists}
	c.JSON(http.StatusOK, resp)
	return
}
