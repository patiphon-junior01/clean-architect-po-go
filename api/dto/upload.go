package dto

type UploadResponse struct {
	FileName    string `json:"fileName"`
	FileURL     string `json:"fileUrl"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Provider    string `json:"provider"`
}
