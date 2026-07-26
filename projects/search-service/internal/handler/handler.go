package handler

import (
	"context"
	"fmt"
	"log/slog"

	searchv1 "projects/search-service/proto/gen/search/v1"
	"search-service/internal/es_client"
	"search-service/internal/indexer"
	"search-service/internal/search"
)

// SearchHandler implements the SearchService gRPC handler.
type SearchHandler struct {
	searcher *search.Searcher
	indexer  *indexer.Indexer
	es       *es_client.Client

	// Embedded to satisfy the gRPC server interface
	searchv1.UnimplementedSearchServiceServer
}

// NewSearchHandler creates a new SearchHandler.
func NewSearchHandler(searcher *search.Searcher, indexer *indexer.Indexer, es *es_client.Client) *SearchHandler {
	return &SearchHandler{
		searcher: searcher,
		indexer:  indexer,
		es:       es,
	}
}

// SearchProducts handles the SearchProducts gRPC request.
func (h *SearchHandler) SearchProducts(ctx context.Context, req *searchv1.SearchProductsRequest) (*searchv1.SearchProductsResponse, error) {
	params := search.SearchParams{
		Query:       req.Query,
		CategoryIDs: req.CategoryIds,
		BrandIDs:    req.BrandIds,
		MinPrice:    req.MinPrice,
		MaxPrice:    req.MaxPrice,
		MinRating:   req.MinRating,
		SortBy:      req.SortBy,
		SortOrder:   req.SortOrder,
		Page:        int(req.Page),
		PageSize:    int(req.PageSize),
	}

	result, err := h.searcher.Search(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Convert to proto response
	products := make([]*searchv1.ProductHit, len(result.Products))
	for i, p := range result.Products {
		products[i] = &searchv1.ProductHit{
			Id:             p.ID,
			Name:           p.Name,
			Description:    p.Description,
			Sku:            p.SKU,
			CategoryId:     p.CategoryID,
			CategoryIds:    p.CategoryIDs,
			BrandId:        p.BrandID,
			BrandName:      p.BrandName,
			Price:          p.Price,
			CompareAtPrice: p.CompareAtPrice,
			CostPrice:      p.CostPrice,
			Quantity:       p.Quantity,
			Rating:         p.Rating,
			ReviewCount:    p.ReviewCount,
			ImageUrls:      p.ImageURLs,
			Metadata:       p.Metadata,
			Score:          *p.Score,
			Status:         p.Status,
			IsFeatured:     p.IsFeatured,
			IsActive:       p.IsActive,
		}
	}

	pagination := &searchv1.Pagination{
		Page:       int32(result.Pagination.Page),
		PageSize:   int32(result.Pagination.PageSize),
		Total:      int32(result.Pagination.Total),
		TotalPages: int32(result.Pagination.TotalPages),
	}

	aggregations := make([]*searchv1.Aggregation, len(result.Aggregations))
	for i, agg := range result.Aggregations {
		buckets := make([]*searchv1.AggBucket, len(agg.Buckets))
		for j, b := range agg.Buckets {
			buckets[j] = &searchv1.AggBucket{
				Key:   b.Key,
				Count: b.Count,
			}
		}
		aggregations[i] = &searchv1.Aggregation{
			Key:    agg.Key,
			Field:  agg.Field,
			Buckets: buckets,
		}
	}

	return &searchv1.SearchProductsResponse{
		Products:     products,
		Pagination:   pagination,
		Aggregations: aggregations,
		TookMs:       result.TookMs,
	}, nil
}

// SuggestProducts handles the SuggestProducts gRPC request.
func (h *SearchHandler) SuggestProducts(ctx context.Context, req *searchv1.SuggestProductsRequest) (*searchv1.SuggestProductsResponse, error) {
	suggestions, err := h.searcher.Suggest(ctx, req.Query, int(req.Limit))
	if err != nil {
		return nil, fmt.Errorf("suggest failed: %w", err)
	}

	suggestionsProto := make([]*searchv1.Suggestion, len(suggestions))
	for i, s := range suggestions {
		suggestionsProto[i] = &searchv1.Suggestion{
			Text:  s.Text,
			Count: int32(s.Count),
		}
	}

	return &searchv1.SuggestProductsResponse{
		Suggestions: suggestionsProto,
	}, nil
}

// IndexProduct handles the IndexProduct gRPC request.
func (h *SearchHandler) IndexProduct(ctx context.Context, req *searchv1.IndexProductRequest) (*searchv1.IndexProductResponse, error) {
	productID := req.ProductId
	if productID == "" {
		return nil, fmt.Errorf("product_id is required")
	}

	// Fetch product from catalog service
	product, err := h.fetchProductFromCatalog(ctx, productID)
	if err != nil {
		slog.Error("Failed to fetch product from catalog", "product_id", productID, "error", err)
		return &searchv1.IndexProductResponse{
			ProductId: productID,
			Indexed:   false,
			Message:   fmt.Sprintf("failed to fetch product from catalog: %v", err),
		}, nil
	}

	if err := h.searcher.IndexProduct(ctx, product); err != nil {
		return &searchv1.IndexProductResponse{
			ProductId: productID,
			Indexed:   false,
			Message:   fmt.Sprintf("failed to index product: %v", err),
		}, nil
	}

	slog.Info("Product indexed successfully", "product_id", productID)
	return &searchv1.IndexProductResponse{
		ProductId: productID,
		Indexed:   true,
		Message:   "product indexed successfully",
	}, nil
}

// ReindexCatalog handles the ReindexCatalog gRPC request.
func (h *SearchHandler) ReindexCatalog(ctx context.Context, req *searchv1.ReindexCatalogRequest) (*searchv1.ReindexCatalogResponse, error) {
	total, indexed, failed, err := h.indexer.ReindexCatalog(ctx)
	if err != nil {
		return &searchv1.ReindexCatalogResponse{
			TotalProducts: int32(total),
			Indexed:       int32(indexed),
			Failed:        int32(failed),
			Message:       fmt.Sprintf("reindex failed: %v", err),
		}, nil
	}

	message := "reindex completed successfully"
	if failed > 0 {
		message = fmt.Sprintf("reindex completed with %d failures", failed)
	}

	return &searchv1.ReindexCatalogResponse{
		TotalProducts: int32(total),
		Indexed:       int32(indexed),
		Failed:        int32(failed),
		Message:       message,
	}, nil
}

// fetchProductFromCatalog fetches a single product from the catalog service.
func (h *SearchHandler) fetchProductFromCatalog(ctx context.Context, productID string) (search.ProductHit, error) {
	// In production, this would call the catalog service gRPC.
	// For now, return a placeholder product.
	return search.ProductHit{
		ID:        productID,
		Name:      "Sample Product",
		Status:    "active",
		IsActive:  true,
		IsFeatured: false,
	}, fmt.Errorf("catalog service not connected")
}
