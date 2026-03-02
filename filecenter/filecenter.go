package filecenter

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type File struct {
	ID        string    `json:"id,omitempty"`
	FileName  string    `json:"file_name,omitempty"`
	FileSize  int64     `json:"file_size,omitempty"`
	FileType  string    `json:"file_type,omitempty"`
	URL       string    `json:"url,omitempty"`
	Alt       string    `json:"alt,omitempty"`
	Status    string    `json:"status,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type UploadTask struct {
	ID        string `json:"id,omitempty"`
	Status    string `json:"status,omitempty"`
	UploadURL string `json:"upload_url,omitempty"`
	FileID    string `json:"file_id,omitempty"`
}

func (s *Service) List(ctx context.Context, cursor string, pageSize int) ([]File, error) {
	params := url.Values{}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	var resp struct {
		Files []File `json:"files"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("files"), params, &resp); err != nil {
		return nil, err
	}
	return resp.Files, nil
}

func (s *Service) CreateUpload(ctx context.Context, fileName string, fileSize int64, fileType string) (*UploadTask, error) {
	var resp struct {
		Task UploadTask `json:"task"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath("files/upload"), map[string]interface{}{"file_name": fileName, "file_size": fileSize, "file_type": fileType}, &resp); err != nil {
		return nil, err
	}
	return &resp.Task, nil
}

func (s *Service) GetUploadTask(ctx context.Context, taskID string) (*UploadTask, error) {
	var resp struct {
		Task UploadTask `json:"task"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("files/upload/tasks/%s", taskID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Task, nil
}

func (s *Service) Get(ctx context.Context, id string) (*File, error) {
	var resp struct {
		File File `json:"file"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("files/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.File, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("files/%s", id)), nil)
}
