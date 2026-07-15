package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"em-server/database"
	"em-server/models"
	"em-server/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func GitHubLogin(c *gin.Context) {
	clientID := os.Getenv("GITHUB_CLIENT_ID")
	redirectURL := os.Getenv("GITHUB_REDIRECT_URL")

	if clientID == "" || redirectURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub OAuth not configured"})
		return
	}

	url := fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=user:email",
		clientID, redirectURL,
	)

	c.Redirect(http.StatusTemporaryRedirect, url)
}

type ExchangeRequest struct {
	Code string `json:"code"`
}

func GitHubExchange(c *gin.Context) {
	var req ExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing code"})
		return
	}

	clientID := os.Getenv("GITHUB_CLIENT_ID")
	clientSecret := os.Getenv("GITHUB_CLIENT_SECRET")
	redirectURL := os.Getenv("GITHUB_REDIRECT_URL")

	tokenResp, err := http.PostForm("https://github.com/login/oauth/access_token",
		map[string][]string{
			"client_id":     {clientID},
			"client_secret": {clientSecret},
			"code":          {req.Code},
			"redirect_uri":  {redirectURL},
		})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get token"})
		return
	}
	defer tokenResp.Body.Close()

	tokenBody, _ := io.ReadAll(tokenResp.Body)
	tokenResult, err := url.ParseQuery(string(tokenBody))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse token response"})
		return
	}

	accessToken := tokenResult.Get("access_token")
	if accessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to get access token"})
		return
	}

	userReq, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	userReq.Header.Set("Authorization", "Bearer "+accessToken)
	userResp, err := http.DefaultClient.Do(userReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user info"})
		return
	}
	defer userResp.Body.Close()

	var githubUser map[string]interface{}
	json.NewDecoder(userResp.Body).Decode(&githubUser)

	githubID := int64(githubUser["id"].(float64))
	githubName := githubUser["login"].(string)

	var oauth models.OAuthGitHub
	oauthResult := database.UsersDB.Where("github_id = ?", githubID).First(&oauth)

	if oauthResult.Error == nil {
		var user models.User
		database.UsersDB.First(&user, oauth.UserID)
		database.UsersDB.Model(&user).Update("last_login", time.Now())

		var role models.Role
		database.UsersDB.First(&role, user.RoleID)

		accessTokenJWT, _ := utils.GenerateAccessToken(user.ID, user.Name)
		refreshTokenJWT, _ := utils.GenerateRefreshToken(user.ID, user.Name)

		c.JSON(http.StatusOK, gin.H{
			"status":        "success",
			"access_token":  accessTokenJWT,
			"refresh_token": refreshTokenJWT,
			"user": gin.H{
				"id":         user.ID,
				"name":       user.Name,
				"role_id":    user.RoleID,
				"role_name":  role.Name,
				"last_login": user.LastLogin,
			},
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"status":      "bind_required",
			"github_id":   githubID,
			"github_name": githubName,
		})
	}
}

type BindRequest struct {
	Name         string `json:"name"`
	Passwd       string `json:"passwd"`
	GitHubID     int64  `json:"github_id"`
	GitHubName   string `json:"github_name"`
	RegisterCode string `json:"register_code"`
	Action       string `json:"action"`
}

func GitHubBind(c *gin.Context) {
	var req BindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var oauth models.OAuthGitHub
	if err := database.UsersDB.Where("github_id = ?", req.GitHubID).First(&oauth).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "this GitHub account is already bound"})
		return
	}

	var user models.User
	if req.Action == "login" {
		if err := database.UsersDB.Where("name = ?", req.Name).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid name or password"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Passwd), []byte(req.Passwd)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid name or password"})
			return
		}
	} else if req.Action == "register" {
		var existingUser models.User
		if err := database.UsersDB.Where("name = ?", req.Name).First(&existingUser).Error; err == nil {
			if err := bcrypt.CompareHashAndPassword([]byte(existingUser.Passwd), []byte(req.Passwd)); err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid name or password"})
				return
			}
			user = existingUser
		} else {
			roleID, ok := RegisterCodes[req.RegisterCode]
			if !ok {
				c.JSON(http.StatusForbidden, gin.H{"error": "invalid register code"})
				return
			}

			hashedPasswd, err := bcrypt.GenerateFromPassword([]byte(req.Passwd), bcrypt.DefaultCost)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
				return
			}

			user = models.User{
				Name:      req.Name,
				Passwd:    string(hashedPasswd),
				RoleID:    roleID,
				LastLogin: time.Now(),
			}
			if err := database.UsersDB.Create(&user).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid action"})
		return
	}

	database.UsersDB.Create(&models.OAuthGitHub{
		UserID:     user.ID,
		GitHubID:   req.GitHubID,
		GitHubName: req.GitHubName,
	})

	var role models.Role
	database.UsersDB.First(&role, user.RoleID)

	accessTokenJWT, _ := utils.GenerateAccessToken(user.ID, user.Name)
	refreshTokenJWT, _ := utils.GenerateRefreshToken(user.ID, user.Name)

	c.JSON(http.StatusOK, gin.H{
		"message":       "bind successful",
		"access_token":  accessTokenJWT,
		"refresh_token": refreshTokenJWT,
		"token_type":    "Bearer",
		"expires_in":    900,
		"user": gin.H{
			"id":         user.ID,
			"name":       user.Name,
			"role_id":    user.RoleID,
			"role_name":  role.Name,
			"last_login": user.LastLogin,
		},
	})
}

func GetMyGitHub(c *gin.Context) {
	userID := c.GetUint("user_id")

	var oauth models.OAuthGitHub
	if err := database.UsersDB.Where("user_id = ?", userID).First(&oauth).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"bound": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"bound":       true,
		"github_id":   oauth.GitHubID,
		"github_name": oauth.GitHubName,
	})
}

func UnbindGitHub(c *gin.Context) {
	userID := c.GetUint("user_id")

	var oauth models.OAuthGitHub
	if err := database.UsersDB.Where("user_id = ?", userID).First(&oauth).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not bound"})
		return
	}

	database.UsersDB.Delete(&oauth)
	c.JSON(http.StatusOK, gin.H{"message": "unbound"})
}
