package shop

type UnlockBody struct {
	Kind string `json:"kind" validate:"required,oneof=skin avatar" enums:"skin,avatar" example:"skin"`
	Name string `json:"name" validate:"required,max=64"                                  example:"wood"`
}

type ItemResponse struct {
	Kind string `json:"kind" enums:"skin,avatar" example:"skin"`
	// Name of the skin (GET /skins/{name}) or avatar (GET /avatars/{name}).
	Name string `json:"name" example:"wood"`
	// Price in coins.
	Price int `json:"price" example:"10"`
	// Whether the logged in user owns the item.
	Owned bool `json:"owned"`
}

type ShopResponse struct {
	// Coins of the logged in user, earned with medals in levels.
	Coins int `json:"coins" example:"12"`
	// Everything for sale, skins first, each kind by price. The default skin
	// and avatar are free and not listed.
	Items []ItemResponse `json:"items"`
}

func toShopResponse(s Shop) ShopResponse {
	items := make([]ItemResponse, len(s.Items))
	for i, it := range s.Items {
		items[i] = ItemResponse{Kind: string(it.Kind), Name: it.Name, Price: it.Price, Owned: it.Owned}
	}
	return ShopResponse{Coins: s.Coins, Items: items}
}
