package ghcatalogv1

import (
	"context"

	"github.com/gofrs/uuid"

	"github.com/AlexanderTal/catalog-service/internal/app/entity"
	"github.com/AlexanderTal/catalog-service/internal/app/mapper"
	mcatv1 "github.com/AlexanderTal/catalog-service/internal/app/mapper/catalog/v1"
	"github.com/AlexanderTal/catalog-service/internal/app/service"
	catalogv1 "github.com/AlexanderTal/catalog-service/internal/pkg/grpc/gen/catalog/v1"
)

type handler struct {
	catalogv1.UnimplementedCatalogServiceServer
	srv service.Product
}

func NewHandler(srv service.Product) catalogv1.CatalogServiceServer {
	return &handler{srv: srv}
}

func (h *handler) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.GetProductResponse, error) {
	guid, err := uuid.FromString(req.GetGuid())
	if err != nil {
		return nil, mapper.ErrorToGRPC(entity.ErrIncorrectParameters)
	}

	products, err := h.srv.GetByGUIDs(ctx, []uuid.UUID{guid})
	if err != nil {
		return nil, mapper.ErrorToGRPC(err)
	}

	if len(products) == 0 {
		return nil, mapper.ErrorToGRPC(entity.ErrNotFound)
	}

	return &catalogv1.GetProductResponse{
		Product: mcatv1.ProductToProto(products[0]),
	}, nil
}

func (h *handler) GetProducts(ctx context.Context, req *catalogv1.GetProductsRequest) (*catalogv1.GetProductsResponse, error) {
	guidsStr := req.GetGuids()
	if len(guidsStr) == 0 {
		return &catalogv1.GetProductsResponse{}, nil
	}

	var guids []uuid.UUID
	for _, g := range guidsStr {
		guid, err := uuid.FromString(g)
		if err != nil {
			return nil, mapper.ErrorToGRPC(entity.ErrIncorrectParameters)
		}
		guids = append(guids, guid)
	}

	products, err := h.srv.GetByGUIDs(ctx, guids)
	if err != nil {
		return nil, mapper.ErrorToGRPC(err)
	}

	foundMap := make(map[uuid.UUID]bool)
	var respProducts []*catalogv1.Product
	for _, p := range products {
		foundMap[p.GUID] = true
		respProducts = append(respProducts, mcatv1.ProductToProto(p))
	}

	var missingGuids []string
	for _, g := range guidsStr {
		parsedGuid, _ := uuid.FromString(g)
		if !foundMap[parsedGuid] {
			missingGuids = append(missingGuids, g)
		}
	}

	return &catalogv1.GetProductsResponse{
		Products:     respProducts,
		MissingGuids: missingGuids,
	}, nil
}
