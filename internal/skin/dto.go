package skin

type SkinResponse struct {
	// "default" or the name of a skin image, see GET /skins/{name}.
	Name string `json:"name" example:"wood"`
	// Whether the logged in user may select the skin.
	Unlocked bool `json:"unlocked"`
}

type SelectSkinBody struct {
	Skin string `json:"skin" validate:"required,max=64" example:"wood"`
}
