package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	
	"github.com/yourusername/image-api-server/models"
)

// ImageHandler 处理图片相关的API请求
type ImageHandler struct {
	service *models.ImageService
}

// NewImageHandler 创建一个新的图片处理器
func NewImageHandler(service *models.ImageService) *ImageHandler {
	return &ImageHandler{
		service: service,
	}
}

// HandleImages 处理 /api/images 的GET和POST请求
func (h *ImageHandler) HandleImages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	switch r.Method {
	case http.MethodGet:
		h.getAll(w, r)
	case http.MethodPost:
		h.create(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "不支持的方法: %s", r.Method)
	}
}

// HandleImageByID 处理 /api/images/{id} 的GET请求
func (h *ImageHandler) HandleImageByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// 从URL中提取ID
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "无效的URL", http.StatusBadRequest)
		return
	}
	
	idStr := parts[3]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "无效的ID", http.StatusBadRequest)
		return
	}
	
	switch r.Method {
	case http.MethodGet:
		h.getByID(w, r, id)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "不支持的方法: %s", r.Method)
	}
}

// getAll 获取所有图片
func (h *ImageHandler) getAll(w http.ResponseWriter, r *http.Request) {
	images, err := h.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	json.NewEncoder(w).Encode(images)
}

// getByID 根据ID获取图片
func (h *ImageHandler) getByID(w http.ResponseWriter, r *http.Request, id int64) {
	image, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	if image == nil {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "未找到ID为%d的图片", id)
		return
	}
	
	json.NewEncoder(w).Encode(image)
}

// create 创建新图片
func (h *ImageHandler) create(w http.ResponseWriter, r *http.Request) {
	var image models.Image
	err := json.NewDecoder(r.Body).Decode(&image)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// 设置时间戳
	now := time.Now()
	image.CreatedAt = now
	image.UpdatedAt = now
	
	err = h.service.Create(&image)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(image)
}