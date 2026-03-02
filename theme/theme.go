package theme

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/imokyou/sashop/internal/client"
)

type Service struct{ Client *client.Client }

type Theme struct {
	ID        string    `json:"id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Role      string    `json:"role,omitempty"`
	Published *bool     `json:"published,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type File struct {
	Key         string    `json:"key,omitempty"`
	Value       string    `json:"value,omitempty"`
	ContentType string    `json:"content_type,omitempty"`
	Size        int       `json:"size,omitempty"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

type FileVersion struct {
	ID        string    `json:"id,omitempty"`
	Key       string    `json:"key,omitempty"`
	Value     string    `json:"value,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type Task struct {
	ID     string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
}

func (s *Service) List(ctx context.Context) ([]Theme, error) {
	var resp struct {
		Themes []Theme `json:"themes"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("themes"), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Themes, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Theme, error) {
	var resp struct {
		Theme Theme `json:"theme"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Theme, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.Client.Delete(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s", id)), nil)
}

func (s *Service) GetDefault(ctx context.Context) (*Theme, error) {
	var resp struct {
		Theme Theme `json:"theme"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath("themes/default"), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Theme, nil
}

func (s *Service) Publish(ctx context.Context, id string) (*Theme, error) {
	var resp struct {
		Theme Theme `json:"theme"`
	}
	if err := s.Client.Patch(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/publish", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Theme, nil
}

func (s *Service) GetTask(ctx context.Context, taskID string) (*Task, error) {
	var resp struct {
		Task Task `json:"task"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/tasks/%s", taskID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Task, nil
}

func (s *Service) Upgrade(ctx context.Context, id string) (*Theme, error) {
	var resp struct {
		Theme Theme `json:"theme"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/upgrade", id)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Theme, nil
}

func (s *Service) GetDocTree(ctx context.Context, id string) ([]File, error) {
	var resp struct {
		Files []File `json:"files"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/doc_tree", id)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Files, nil
}

func (s *Service) GetFile(ctx context.Context, themeID, key string) (*File, error) {
	params := url.Values{"key": {key}}
	var resp struct {
		File File `json:"file"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/files", themeID)), params, &resp); err != nil {
		return nil, err
	}
	return &resp.File, nil
}

func (s *Service) CreateFile(ctx context.Context, themeID string, f *File) (*File, error) {
	var resp struct {
		File File `json:"file"`
	}
	if err := s.Client.Post(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/files", themeID)), map[string]interface{}{"file": f}, &resp); err != nil {
		return nil, err
	}
	return &resp.File, nil
}

func (s *Service) DeleteFile(ctx context.Context, themeID, key string) error {
	path := s.Client.BuildPath(fmt.Sprintf("themes/%s/files", themeID)) + "?key=" + url.QueryEscape(key)
	return s.Client.Delete(ctx, path, nil)
}

func (s *Service) UpdateFile(ctx context.Context, themeID string, f *File) (*File, error) {
	var resp struct {
		File File `json:"file"`
	}
	if err := s.Client.Patch(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/files", themeID)), map[string]interface{}{"file": f}, &resp); err != nil {
		return nil, err
	}
	return &resp.File, nil
}

func (s *Service) RenameFile(ctx context.Context, themeID, oldKey, newKey string) (*File, error) {
	var resp struct {
		File File `json:"file"`
	}
	if err := s.Client.Put(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/files/rename", themeID)), map[string]interface{}{"old_key": oldKey, "new_key": newKey}, &resp); err != nil {
		return nil, err
	}
	return &resp.File, nil
}

func (s *Service) GetFileVersions(ctx context.Context, themeID, key string) ([]FileVersion, error) {
	params := url.Values{"key": {key}}
	var resp struct {
		Versions []FileVersion `json:"versions"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/files/versions", themeID)), params, &resp); err != nil {
		return nil, err
	}
	return resp.Versions, nil
}

func (s *Service) GetFileVersion(ctx context.Context, themeID, versionID string) (*FileVersion, error) {
	var resp struct {
		Version FileVersion `json:"version"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/files/versions/%s", themeID, versionID)), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Version, nil
}

func (s *Service) GetAllFileVersions(ctx context.Context, themeID string) ([]FileVersion, error) {
	var resp struct {
		Versions []FileVersion `json:"versions"`
	}
	if err := s.Client.Get(ctx, s.Client.BuildPath(fmt.Sprintf("themes/%s/versions", themeID)), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Versions, nil
}
