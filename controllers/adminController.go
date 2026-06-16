package controllers

import (
	"net/http"
	"strconv"

	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Admin(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	// Pagination Setup
	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limitStr := c.DefaultQuery("limit", "5")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || (limit != 5 && limit != 10 && limit != 15) {
		limit = 5
	}

	offset := (page - 1) * limit

	var total int64
	config.DB.Model(&models.Admin{}).Count(&total)

	var adminList []models.Admin
	config.DB.Limit(limit).Offset(offset).Find(&adminList)

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	hasPrev := page > 1
	hasNext := page < totalPages
	prevPage := page - 1
	nextPage := page + 1

	var pages []int
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	c.HTML(http.StatusOK, "admin", gin.H{
		"title":      "Data Admin",
		"user":       user,
		"content":    "admin",
		"adminList":  adminList,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
		"offset":     offset,
		"limit":      limit,
		"hasPrev":    hasPrev,
		"hasNext":    hasNext,
		"prevPage":   prevPage,
		"nextPage":   nextPage,
		"pages":      pages,
	})
}

func StoreAdmin(c *gin.Context) {
	nama := c.PostForm("nama")
	role, _ := strconv.Atoi(c.PostForm("role"))
	username := c.PostForm("username")
	password := c.PostForm("password")

	// Hash password using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.String(http.StatusInternalServerError, "Gagal memproses password")
		return
	}

	admin := models.Admin{
		Nama:     nama,
		Role:     role,
		Username: username,
		Password: string(hashedPassword),
	}

	config.DB.Create(&admin)
	c.Redirect(http.StatusSeeOther, "/admin")
}

func DeleteAdmin(c *gin.Context) {
	id := c.Param("id")
	var admin models.Admin
	config.DB.First(&admin, id)
	config.DB.Delete(&admin)
	c.Redirect(http.StatusSeeOther, "/admin")
}

func EditAdmin(c *gin.Context) {
	id := c.Param("id")
	var admin models.Admin
	config.DB.First(&admin, id)
	c.JSON(http.StatusOK, admin)
}

func UpdateAdmin(c *gin.Context) {
	id := c.PostForm("id_admin")
	var admin models.Admin
	config.DB.First(&admin, id)

	admin.Nama = c.PostForm("nama")
	admin.Role, _ = strconv.Atoi(c.PostForm("role"))
	admin.Username = c.PostForm("username")

	password := c.PostForm("password")
	if password != "" {
		// Hash password only if the password input is not empty
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			c.String(http.StatusInternalServerError, "Gagal memproses password")
			return
		}
		admin.Password = string(hashedPassword)
	}

	config.DB.Save(&admin)
	c.Redirect(http.StatusSeeOther, "/admin")
}

func Profile(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	idAdmin := session.Get("id_admin")
	var admin models.Admin
	if idAdmin != nil {
		config.DB.First(&admin, idAdmin)
	}

	c.HTML(http.StatusOK, "profile", gin.H{
		"title":   "Profile Saya",
		"user":    user,
		"content": "profile",
		"admin":   admin,
	})
}

func UpdateProfile(c *gin.Context) {
	session := sessions.Default(c)
	idAdmin := session.Get("id_admin")
	if idAdmin == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var admin models.Admin
	config.DB.First(&admin, idAdmin)

	admin.Nama = c.PostForm("nama")
	admin.Username = c.PostForm("username")

	password := c.PostForm("password")
	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err == nil {
			admin.Password = string(hashedPassword)
		}
	}

	config.DB.Save(&admin)

	// Update session data
	session.Set("user", admin.Nama)
	session.Set("username", admin.Username)
	session.Save()

	c.Redirect(http.StatusSeeOther, "/profile")
}
