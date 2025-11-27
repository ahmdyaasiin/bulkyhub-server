package dto

type CreateFileRequest struct {
	Filename    string `json:"filename" validate:"required,max=128"`
	ContentType string `json:"content_type" validate:"required"`
	Size        int64  `json:"size" validate:"required,gt=0,lte=5242880"`
}

type CreateFileResponse struct {
	PresignURL string `json:"upload_url"`
	Key        string `json:"key"`
	PublicURL  string `json:"public_url"`
	ExpiresIn  int64  `json:"expires_in"`
}
