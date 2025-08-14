package controllers

import (
	firebaseapp "TheList/firebase"
	"TheList/models"
	"cloud.google.com/go/firestore"
	"context"
	"errors"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const usersCol = "users"

type RegisterInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterUser godoc
// @Summary Register a new user
// @Description Register with name, email and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body RegisterInput true "User registration input"
// @Success 201 {object} models.User
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string "Email already registered"
// @Failure 500 {object} map[string]string
// @Router /users/register [post]
func RegisterUser(c *gin.Context) {
	var in RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	db := firebaseapp.Client()
	ctx := context.Background()

	// ensure unique email
	exists, err := emailExists(ctx, db, email)
	if err != nil {
		log.Println("emailExists:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	u := models.User{
		ID:        uuid.New().String(),
		Name:      in.Name,
		Email:     email,
		Password:  string(hash),
		CreatedAt: time.Now(),
	}

	if _, err := db.Collection(usersCol).Doc(u.ID).Set(ctx, u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}
	u.Password = ""
	c.JSON(http.StatusCreated, u)
}

type LoginInput struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginUser godoc
// @Summary Login a user
// @Description Authenticate user with email and password
// @Tags users
// @Accept json
// @Produce json
// @Param credentials body LoginInput true "Login credentials"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /users/login [post]
func LoginUser(c *gin.Context) {
	var in LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	db := firebaseapp.Client()
	ctx := context.Background()

	//var u models.User
	u, err := getUserByEmail(ctx, db, email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	u.Password = ""
	c.JSON(http.StatusOK, u)
}

// GetUserById godoc
// @Summary Get a user by ID
// @Description Retrieve user details by user ID
// @Tags users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} models.User
// @Failure 404 {object} map[string]string
// @Router /users/{id} [get]
func GetUserById(c *gin.Context) {
	id := c.Param("id")
	db := firebaseapp.Client()
	ctx := context.Background()

	doc, err := db.Collection(usersCol).Doc(id).Get(ctx)
	if err != nil || !doc.Exists() {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	var u models.User
	if err := doc.DataTo(&u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "decode error"})
		return
	}
	u.Password = ""
	c.JSON(http.StatusOK, u)
}

// GetUserByEmailQuery godoc
// @Summary Get a user by email
// @Tags users
// @Produce json
// @Param email query string true "User Email"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /users/email [get]
func GetUserByEmailQuery(c *gin.Context) {
	email := strings.ToLower(strings.TrimSpace(c.Query("email")))
	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email is required"})
		return
	}
	db := firebaseapp.Client()
	ctx := context.Background()

	u, err := getUserByEmail(ctx, db, email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	u.Password = ""
	c.JSON(http.StatusOK, u)
}

func emailExists(ctx context.Context, db *firestore.Client, email string) (bool, error) {
	iter := db.Collection(usersCol).Where("email", "==", email).Limit(1).Documents(ctx)
	defer iter.Stop()
	_, err := iter.Next()
	if errors.Is(err, iterator.Done) {
		return false, nil
	}
	return err == nil, err
}

func getUserByEmail(ctx context.Context, db *firestore.Client, email string) (models.User, error) {
	var u models.User
	iter := db.Collection(usersCol).Where("email", "==", email).Limit(1).Documents(ctx)
	defer iter.Stop()
	doc, err := iter.Next()
	if err != nil {
		return u, err
	}
	if err := doc.DataTo(&u); err != nil {
		return u, err
	}
	return u, nil
}
