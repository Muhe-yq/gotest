package products

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Muhe-yq/gotest/models"
	"github.com/Muhe-yq/gotest/utils"
)

// 模拟产品数据
var products = []models.Product{
	{ID: 1, Name: "Product A", Price: 100.0},
	{ID: 2, Name: "Product B", Price: 200.0},
}

// StartProductService 启动产品服务
func StartProductService(port string) {
	http.HandleFunc("/products", getProducts)
	http.HandleFunc("/products/create", createProduct)
	http.HandleFunc("/products/users", getProductUsers)
	fmt.Printf("Product Service running on port %s\n", port)
	http.ListenAndServe(":"+port, nil)
}

// getProductUsers 获取产品相关的用户（调用 userService）
func getProductUsers(w http.ResponseWriter, r *http.Request) {
	var userList []models.User
	err := utils.GetRequest("http://localhost:8081/users", &userList)
	if err != nil {
		http.Error(w, "Failed to get users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Users fetched from User Service",
		"users":   userList,
	})
}

// getProducts 获取所有产品
func getProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

// createProduct 创建新产品
func createProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var newProduct models.Product
	if err := json.NewDecoder(r.Body).Decode(&newProduct); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 生成新ID
	newProduct.ID = len(products) + 1
	products = append(products, newProduct)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newProduct)
}
