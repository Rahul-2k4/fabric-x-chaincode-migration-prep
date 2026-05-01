package migration

import (
	"encoding/json"
	"fmt"
)

type Asset struct {
	ID             string `json:"id"`
	Color          string `json:"color"`
	Size           int    `json:"size"`
	Owner          string `json:"owner"`
	AppraisedValue int    `json:"appraisedValue"`
}

type AssetContract struct {
	state State
}

func NewAssetContract(state State) *AssetContract {
	return &AssetContract{state: state}
}

func (c *AssetContract) CreateAsset(id, color string, size int, owner string, appraisedValue int) error {
	existing, err := c.state.GetState(id)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("asset %q already exists", id)
	}

	asset := Asset{
		ID:             id,
		Color:          color,
		Size:           size,
		Owner:          owner,
		AppraisedValue: appraisedValue,
	}
	payload, err := json.Marshal(asset)
	if err != nil {
		return err
	}
	return c.state.PutState(id, payload)
}

func (c *AssetContract) ReadAsset(id string) (Asset, error) {
	payload, err := c.state.GetState(id)
	if err != nil {
		return Asset{}, err
	}
	if payload == nil {
		return Asset{}, fmt.Errorf("asset %q does not exist", id)
	}

	var asset Asset
	if err := json.Unmarshal(payload, &asset); err != nil {
		return Asset{}, err
	}
	return asset, nil
}
