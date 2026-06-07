package controller

import (
	"bubble/dao"
	"bubble/models"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func IndexHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func CreateTodo(c *gin.Context) {
	var body struct {
		Title string `json:"title"`
	}
	c.BindJSON(&body)
	userID := c.GetUint("user_id")
	todo := &models.Todo{Title: body.Title, UserID: userID}
	err := models.CreateATodo(todo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		dao.CacheDel(fmt.Sprintf("todo_list:%d", userID))
		c.JSON(http.StatusOK, todo)
	}
}

func GetTodoList(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	keyword := c.Query("keyword")

	if page == 1 && keyword == "" {
		cacheKey := fmt.Sprintf("todo_list:%d", userID)
		cached := dao.CacheGet(cacheKey)
		if cached != "" {
			c.Header("X-Cache", "hit")
			c.String(http.StatusOK, cached)
			return
		}
	}

	todoList, total, err := models.GetTodoList(page, size, keyword, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	result := gin.H{
		"code":  200,
		"data":  todoList,
		"total": total,
		"page":  page,
		"size":  size,
	}

	if page == 1 && keyword == "" {
		cacheKey := fmt.Sprintf("todo_list:%d", userID)
		dao.CacheSet(cacheKey, result, 1*time.Minute)
		c.Header("X-Cache", "miss")
	}

	c.JSON(http.StatusOK, result)
}

func UpdateATodo(c *gin.Context) {
	id := c.Param("id")
	todo, err := models.GetATodo(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}
	todo.Status = !todo.Status
	models.UpdateATodo(todo)

	// 完成 +1，撤销 -1
	if todo.Status {
		dao.IncrScore(todo.UserID, c.GetString("username"))
	} else {
		dao.DecrScore(todo.UserID, c.GetString("username"))
	}

	dao.CacheDel(fmt.Sprintf("todo_list:%d", todo.UserID))
	c.JSON(http.StatusOK, todo)
}
func DeleteATodo(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	// 查一下这条待办是不是已完成
	todo, err := models.GetATodo(id)
	if err == nil && todo.Status {
		dao.DecrScore(userID, c.GetString("username")) // 已完成 → 减分
	}

	if err := models.DeleteATodo(id); err != nil {
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
	} else {
		dao.CacheDel(fmt.Sprintf("todo_list:%d", userID))
		c.JSON(http.StatusOK, gin.H{"msg": "删除成功"})
	}
}

// 排行榜
func GetRank(c *gin.Context) {
	rankList := dao.GetRankList()
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": rankList,
	})
}
