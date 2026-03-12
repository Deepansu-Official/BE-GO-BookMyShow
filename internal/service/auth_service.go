package service

import (
	"errors"
	"time"

	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

var (

	// Error message - If signing method is wrong
	ErrInvalidSigningMethod = errors.New("Unexpected signing method")

	// Error message - If token is invalid/expired
	ErrInvalidToken = errors.New("Invalid token")

	// Error message - If claims are invalid
	ErrInvalidClaims = errors.New("Invalid claims")

	// Error message - If userId in the claims is invalid
	ErrInvalidUserId = errors.New("Invalid user_id")
)

// AuthService holds the dependencies for dependency injection
type AuthService struct {

	// config is the pointer to the server config instance
	config *config.Config
}

// NewAuthService is the constructor for the AuthService
func NewAuthService(config *config.Config) *AuthService {
	return &AuthService{
		config: config,
	}
}

// CreateToken is a method of AuthService
// It takes in a user id and creates a token by passing the userId in claims
// Also sets expiry for the token from server config
func (authService *AuthService) CreateToken(userId int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"userID": userId,
			"exp":    time.Now().Add(time.Hour * time.Duration(authService.config.AccessExpiryHours)).Unix(),
		})

	tokenString, err := token.SignedString([]byte(authService.config.JWTSecret))

	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateToken is a method of AuthService
// It takes in a token and validates it
func (authService *AuthService) ValidateToken(tokenString string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidSigningMethod
		}

		return []byte(authService.config.JWTSecret), nil
	})

	// Checks error in parsing the token and if the token is valid
	if err != nil && !token.Valid {
		return 0, ErrInvalidToken
	}

	// Checks if there is an error in extracting claims from the token
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, ErrInvalidClaims
	}

	// Checks if the user id is a valid user id
	userIDFloat, ok := claims["userID"].(float64)
	if !ok {
		return 0, ErrInvalidUserId
	}

	userID := uint(userIDFloat)

	return userID, nil
}
