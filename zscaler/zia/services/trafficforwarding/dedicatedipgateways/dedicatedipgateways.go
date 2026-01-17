package dedicatedipgateways

import (
	"context"
	"fmt"

	"github.com/zscaler/zscaler-sdk-go/v3/zscaler"
	"github.com/zscaler/zscaler-sdk-go/v3/zscaler/zia/services/common"
)

const (
	dedicatedIPGatewaysEndpoint = "/zia/api/v1/dedicatedIPGateways"
)

// DedicatedIPGateways provides dedicated IP gateway details for forwarding control.
type DedicatedIPGateways struct {
	// Unique identifier for the dedicated IP gateway
	ID int `json:"id,omitempty"`

	// The name of the dedicated IP gateway
	Name string `json:"name,omitempty"`

	// Additional details about the dedicated IP gateway
	Description string `json:"description,omitempty"`

	// The primary data center for the dedicated IP gateway
	PrimaryDataCenter *PrimaryDataCenter `json:"primaryDataCenter,omitempty"`

	// When the dedicated IP gateway was created
	CreateTime int `json:"createTime,omitempty"`

	// When the dedicated IP gateway was last modified
	LastModifiedTime int `json:"lastModifiedTime,omitempty"`

	// Who modified the dedicated IP gateway last
	LastModifiedBy *LastModifiedBy `json:"lastModifiedBy,omitempty"`

	// Indicates whether this is the default dedicated IP gateway
	Default bool `json:"default,omitempty"`
}

type PrimaryDataCenter struct {
	// Identifier that uniquely identifies a data center
	ID int `json:"id,omitempty"`

	// The configured name of the entity
	Name string `json:"name,omitempty"`
}

type LastModifiedBy struct {
	// Identifier that uniquely identifies an entity
	ID int `json:"id,omitempty"`

	// The configured name of the entity
	Name       string                 `json:"name,omitempty"`
	Extensions map[string]interface{} `json:"extensions,omitempty"`
}

func Get(ctx context.Context, service *zscaler.Service, gatewayID int) (*DedicatedIPGateways, error) {
	var gateway DedicatedIPGateways
	err := service.Client.Read(ctx, fmt.Sprintf("%s/%d", dedicatedIPGatewaysEndpoint, gatewayID), &gateway)
	if err != nil {
		return nil, err
	}

	service.Client.GetLogger().Printf("[DEBUG]Returning dedicated IP gateway from Get: %d", gateway.ID)
	return &gateway, nil
}

func GetAll(ctx context.Context, service *zscaler.Service) ([]DedicatedIPGateways, error) {
	var gateways []DedicatedIPGateways
	err := common.ReadAllPages(ctx, service.Client, dedicatedIPGatewaysEndpoint, &gateways)
	return gateways, err
}
