package models

import (
	"fmt"
	"sync"
	"time"
)

// Image 表示图片数据模型
type Image struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	URL           string    `json:"url"`
	Size          int64     `json:"size"`
	CompressedSize int64    `json:"compressed_size,omitempty"`
	Format        string    `json:"format"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ImageService 提供图片相关的数据库操作
type ImageService struct {
	// 内存存储
	images     map[int64]*Image
	nextID     int64
	mutex      sync.RWMutex
}

// NewImageService 创建一个新的图片服务
func NewImageService() *ImageService {
	service := &ImageService{
		images: make(map[int64]*Image),
		nextID: 1,
	}
	
	// 添加一个示例图片
	service.images[1] = &Image{
		ID:        1,
		Name:      "sample.jpg",
		URL:       "https://example.com/images/sample.jpg",
		Size:      1024000,
		Format:    "jpg",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	service.nextID = 2
	
	return service
}

// GetAll 获取所有图片
func (s *ImageService) GetAll() ([]Image, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	images := make([]Image, 0, len(s.images))
	for _, img := range s.images {
		images = append(images, *img)
	}
	return images, nil
}

// GetByID 根据ID获取图片
func (s *ImageService) GetByID(id int64) (*Image, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	
	image, exists := s.images[id]
	if !exists {
		return nil, nil
	}
	return image, nil
}

// Create 创建新图片记录
func (s *ImageService) Create(image *Image) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	image.ID = s.nextID
	s.nextID++
	
	// 创建副本存储
	imageCopy := *image
	s.images[image.ID] = &imageCopy
	
	return nil
}

// Update 更新图片记录
func (s *ImageService) Update(image *Image) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	_, exists := s.images[image.ID]
	if !exists {
		return fmt.Errorf("图片ID %d 不存在", image.ID)
	}
	
	image.UpdatedAt = time.Now()
	imageCopy := *image
	s.images[image.ID] = &imageCopy
	
	return nil
}

// Delete 删除图片记录
func (s *ImageService) Delete(id int64) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	_, exists := s.images[id]
	if !exists {
		return fmt.Errorf("图片ID %d 不存在", id)
	}
	
	delete(s.images, id)
	return nil
}