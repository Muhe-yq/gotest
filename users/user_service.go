package users

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Muhe-yq/gotest/models"
	"github.com/Muhe-yq/gotest/utils"
)

// 模拟用户数据
var users = []models.User{
	{ID: 1, Name: "Alice", Age: 25},
	{ID: 2, Name: "Bob", Age: 30},
}

// StartUserService 启动用户服务
func StartUserService(port string) {
	http.HandleFunc("/users", getUsers)
	http.HandleFunc("/users/create", createUser)
	http.HandleFunc("/users/products", getUserProducts)
	fmt.Printf("User Service running on port %s\n", port)
	http.ListenAndServe(":"+port, nil)
}

// getUserProducts 获取用户相关的产品（调用 productService）
func getUserProducts(w http.ResponseWriter, r *http.Request) {
	var productList []models.Product
	err := utils.GetRequest("http://localhost:8082/products", &productList)
	if err != nil {
		http.Error(w, "Failed to get products: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "Products fetched from Product Service",
		"products": productList,
	})
}

// getUsers 获取所有用户
func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// createUser 创建新用户
func createUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newUser models.User
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 生成新ID
	newUser.ID = len(users) + 1
	users = append(users, newUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}
