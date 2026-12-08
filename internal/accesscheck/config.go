package accesscheck

const accessProviderType = "googlecloud"

type accessConfig struct {
	ProjectId         string `json:"projectId"`
	ServiceAccountKey string `json:"serviceAccountKey"`
}
