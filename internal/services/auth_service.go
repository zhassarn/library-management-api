package services

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"library-management-api/internal/models"
	"library-management-api/internal/repository"
)

const tokenIssuer = "library-management-api"

var (
	ErrTokenMissing = unauthorized("TOKEN_MISSING", "Авторизация токені жоқ")
	ErrTokenInvalid = unauthorized("TOKEN_INVALID", "Токен жарамсыз")
	ErrTokenExpired = unauthorized("TOKEN_EXPIRED", "Токеннің мерзімі өтіп кеткен")

	errInvalidCredentials = unauthorized("INVALID_CREDENTIALS", "Email/username немесе құпиясөз қате")
	dummyPasswordHash, _  = bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcrypt.DefaultCost)
)

type Claims struct {
	UserID int    `json:"userId"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenManager(secret string, ttl time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), ttl: ttl}
}

func (m *TokenManager) Generate(user *models.User) (string, time.Time, error) {
	return m.GenerateAt(user, time.Now())
}

func (m *TokenManager) GenerateAt(user *models.User, issuedAt time.Time) (string, time.Time, error) {
	expiresAt := issuedAt.Add(m.ttl)
	claims := Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(user.ID),
			Issuer:    tokenIssuer,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	return token, expiresAt, err
}

func (m *TokenManager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}
	if !token.Valid || claims.UserID <= 0 || !isKnownRole(claims.Role) {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}

func isKnownRole(role string) bool {
	return role == models.RoleAdmin || role == models.RoleUser
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

type AuthService struct {
	users  *repository.UserRepository
	tokens *TokenManager
}

func NewAuthService(db *sql.DB, tokens *TokenManager) *AuthService {
	return &AuthService{users: repository.NewUserRepository(db), tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, in models.RegisterInput) (*models.User, error) {
	in = normalizeRegisterInput(in)
	if err := validateRegister(in); err != nil {
		return nil, err
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, newError(500, "INTERNAL_ERROR", "Құпиясөзді хештеу қатесі")
	}
	user := &models.User{
		Username:     in.Username,
		Email:        in.Email,
		PasswordHash: hash,
		Role:         models.RoleUser,
	}
	if err := s.users.Create(ctx, user); err != nil {
		if constraint, ok := repository.UniqueViolation(err); ok {
			if constraint == "users_username_key" {
				return nil, conflict("USERNAME_ALREADY_EXISTS", "Бұл username бұрын тіркелген")
			}
			return nil, conflict("EMAIL_ALREADY_EXISTS", "Бұл email бұрын тіркелген")
		}
		return nil, dbError(err)
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, in models.LoginInput) (*models.LoginResult, error) {
	if in.Password == "" || (in.Email == "" && in.Username == "") {
		return nil, badRequest("VALIDATION_ERROR", "email (немесе username) және password өрістері міндетті")
	}

	var user *models.User
	var err error
	if in.Email != "" {
		user, err = s.users.GetByEmail(ctx, in.Email)
	} else {
		user, err = s.users.GetByUsername(ctx, in.Username)
	}
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(in.Password))
			return nil, errInvalidCredentials
		}
		return nil, dbError(err)
	}
	if !CheckPassword(user.PasswordHash, in.Password) {
		return nil, errInvalidCredentials
	}

	token, expiresAt, err := s.tokens.Generate(user)
	if err != nil {
		return nil, newError(500, "INTERNAL_ERROR", "Токен жасау қатесі")
	}
	return &models.LoginResult{Token: token, TokenType: "Bearer", ExpiresAt: expiresAt, User: *user}, nil
}

func (s *AuthService) Me(ctx context.Context, userID int) (*models.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, notFoundOr(err, ErrTokenInvalid)
	}
	return user, nil
}
