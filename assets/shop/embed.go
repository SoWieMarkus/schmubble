// Package shop holds the prices of the skins and avatars players unlock
// with coins. The default skin and avatar are free and not listed.
package shop

import (
	_ "embed"
	"encoding/json"
	"sort"
)

// Kind is what an item changes: the back of the tiles or the avatar.
type Kind string

const (
	KindSkin   Kind = "skin"
	KindAvatar Kind = "avatar"
)

// Default is the name of the free skin and avatar.
const Default = "default"

// Item is something a player can unlock.
type Item struct {
	Kind  Kind
	Name  string
	Price int
}

//go:embed prices.json
var pricesJSON []byte

var prices = map[Kind]map[string]int{}

func init() {
	var file struct {
		Skins   map[string]int `json:"skins"`
		Avatars map[string]int `json:"avatars"`
	}
	if err := json.Unmarshal(pricesJSON, &file); err != nil {
		panic("failed to read shop prices: " + err.Error())
	}
	prices[KindSkin] = file.Skins
	prices[KindAvatar] = file.Avatars
}

// Price returns the price of an item. ok is false for the free defaults and
// for items that are not for sale.
func Price(kind Kind, name string) (price int, ok bool) {
	price, ok = prices[kind][name]
	return price, ok
}

// Items lists everything for sale, skins first, each kind by price and name.
func Items() []Item {
	var items []Item
	for _, kind := range []Kind{KindSkin, KindAvatar} {
		start := len(items)
		for name, price := range prices[kind] {
			items = append(items, Item{Kind: kind, Name: name, Price: price})
		}
		part := items[start:]
		sort.Slice(part, func(i, j int) bool {
			if part[i].Price != part[j].Price {
				return part[i].Price < part[j].Price
			}
			return part[i].Name < part[j].Name
		})
	}
	return items
}
