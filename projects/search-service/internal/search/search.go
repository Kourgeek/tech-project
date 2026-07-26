package search

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/olivere/elastic/v7"
	"search-service/internal/es_client"
)

// Searcher holds search logic and dependencies.
type Searcher struct {
	es *es_client.Client
}

// NewSearcher creates a new Searcher.
func NewSearcher(es *es_client.Client) *Searcher {
	return &Searcher{es: es}
}

// SearchParams holds all search parameters.
type SearchParams struct {
	Query       string
	CategoryIDs []string
	BrandIDs    []string
	MinPrice    *float64
	MaxPrice    *float64
	MinRating   *float64
	SortBy      string
	SortOrder   string
	Page        int
	PageSize    int
}

// SearchResult holds the search results.
type SearchResult struct {
	Products    []ProductHit
	Pagination  Pagination
	Aggregations []Aggregation
	TookMs      float64
}

// ProductHit represents a matched product.
type ProductHit struct {
	ID            string
	Name          string
	Description   string
	SKU           string
	CategoryID    string
	CategoryIDs   []string
	BrandID       string
	BrandName     string
	Price         float64
	CompareAtPrice float64
	CostPrice     float64
	Quantity      int32
	Rating        float64
	ReviewCount   int32
	ImageURLs     []string
	Metadata      map[string]string
	Score         float64
	Status        string
	IsFeatured    bool
	IsActive      bool
}

// Pagination holds pagination info.
type Pagination struct {
	Page       int
	PageSize   int
	Total      int
	TotalPages int
}

// Aggregation holds aggregation data.
type Aggregation struct {
	Key    string
	Field  string
	Buckets []AggBucket
}

// AggBucket holds a single aggregation bucket.
type AggBucket struct {
	Key   string
	Count int64
}

// Search performs a full-text search with filters.
func (s *Searcher) Search(ctx context.Context, params SearchParams) (*SearchResult, error) {
	// Build bool query
	boolQuery := elastic.NewBoolQuery()

	// Full-text query on name, description, brand_name
	if params.Query != "" {
		multiMatch := elastic.NewMultiMatchQuery(params.Query).
			Type("cross_fields").
			Fields("name^3", "description^1.5", "brand_name^2", "sku").
			Operator("and")
		boolQuery = boolQuery.Must(multiMatch)
	} else {
		boolQuery = boolQuery.Must(elastic.NewMatchAllQuery())
	}

	// Filter by category IDs
	if len(params.CategoryIDs) > 0 {
		termsQuery := elastic.NewTermsQuery("category_ids", params.CategoryIDs...)
		boolQuery = boolQuery.Filter(termsQuery)
	}

	// Filter by brand IDs
	if len(params.BrandIDs) > 0 {
		termsQuery := elastic.NewTermsQuery("brand_id", params.BrandIDs...)
		boolQuery = boolQuery.Filter(termsQuery)
	}

	// Filter by price range
	if params.MinPrice != nil || params.MaxPrice != nil {
		rangeQuery := elastic.NewRangeQuery("price")
		if params.MinPrice != nil {
			rangeQuery = rangeQuery.Gte(*params.MinPrice)
		}
		if params.MaxPrice != nil {
			rangeQuery = rangeQuery.Lte(*params.MaxPrice)
		}
		boolQuery = boolQuery.Filter(rangeQuery)
	}

	// Filter by minimum rating
	if params.MinRating != nil {
		rangeQuery := elastic.NewRangeQuery("rating").Gte(*params.MinRating)
		boolQuery = boolQuery.Filter(rangeQuery)
	}

	// Only active products
	boolQuery = boolQuery.Filter(elastic.NewTermQuery("is_active", true))

	// Build the search query
	query := elastic.NewBoolQuery().Must(boolQuery)

	// Add aggregations
	aggQuery := elastic.NewSearchSource().Query(query)

	// Category aggregation
	if len(params.CategoryIDs) == 0 {
		aggQuery = aggQuery.Aggregation("categories",
			elastic.NewTermsAggregation().
				Field("category_ids").
				Size(20).
				SubAggregation("product_count", elastic.NewCardinalityAggregation().Field("id")),
		)
	}

	// Brand aggregation
	if len(params.BrandIDs) == 0 {
		aggQuery = aggQuery.Aggregation("brands",
			elastic.NewTermsAggregation().
				Field("brand_id.keyword").
				Size(20).
				SubAggregation("product_count", elastic.NewCardinalityAggregation().Field("id")),
		)
	}

	// Price range aggregation
	aggQuery = aggQuery.Aggregation("price_range",
		elastic.NewRangeAggregation().
			Field("price").
			From(0).
			To(1000000).
			Intervals(elastic.NewRangeInterval(0).From(0).To(100).SubAggregation("count", elastic.NewCardinalityAggregation().Field("id")),
				elastic.NewRangeInterval(100).From(100).To(500).SubAggregation("count", elastic.NewCardinalityAggregation().Field("id")),
				elastic.NewRangeInterval(500).From(500).To(1000).SubAggregation("count", elastic.NewCardinalityAggregation().Field("id")),
				elastic.NewRangeInterval(1000).From(1000).To(5000).SubAggregation("count", elastic.NewCardinalityAggregation().Field("id")),
				elastic.NewRangeInterval(5000).From(5000).To(10000).SubAggregation("count", elastic.NewCardinalityAggregation().Field("id")),
				elastic.NewRangeInterval(10000).From(10000).To(1000000).SubAggregation("count", elastic.NewCardinalityAggregation().Field("id")),
			),
	)

	// Sorting
	sortBy := params.SortBy
	if sortBy == "" {
		sortBy = "relevance"
	}

	switch sortBy {
	case "price_asc":
		aggQuery = aggQuery.Sort("price", true)
	case "price_desc":
		aggQuery = aggQuery.Sort("price", false)
	case "rating":
		aggQuery = aggQuery.Sort("rating", params.SortOrder == "desc")
	case "popularity":
		aggQuery = aggQuery.Sort("review_count", params.SortOrder == "desc")
	case "name":
		aggQuery = aggQuery.Sort("name.keyword", params.SortOrder == "desc")
	case "relevance", "":
		// Default: no sort needed for relevance
	}

	// Pagination
	pageSize := params.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	page := params.Page
	if page <= 0 {
		page = 1
	}
	from := (page - 1) * pageSize

	result, err := s.es.Client().
		Index(s.es.Config().ESIndexName).
		Search(aggQuery).
		From(from).
		Size(pageSize).
		Highlight(
			elastic.NewHighlight().
				PreTags(params.Query != "" ? "<mark>" : "").
				PostTags(params.Query != "" ? "</mark>" : "").
				Fields("name", "description"),
		).
		FetchSourceContext(
			elastic.NewFetchSourceContext(true).
				Include("id", "name", "description", "sku", "category_id", "category_ids",
					"brand_id", "brand_name", "price", "compare_at_price", "cost_price",
					"quantity", "rating", "review_count", "image_urls", "metadata",
					"status", "is_featured", "is_active"),
		).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Parse hits
	var products []ProductHit
	for _, hit := range result.Hits.Hits {
		var p ProductHit
		if err := s.es.Client().Decoder().Decode(hit.Source, &p); err != nil {
			slog.Warn("failed to decode hit", "error", err)
			continue
		}
		p.Score = hit.Score
		if hit.Highlight != nil {
			if nameHl := hit.Highlight["name"]; len(nameHl) > 0 {
				p.Name = nameHl[0]
			}
			if descHl := hit.Highlight["description"]; len(descHl) > 0 {
				p.Description = descHl[0]
			}
		}
		products = append(products, p)
	}

	// Parse aggregations
	var aggregations []Aggregation

	// Categories aggregation
	if categoriesAgg, found, _ := result.Aggregations.Terms("categories"); found {
		for _, bucket := range categoriesAgg.Buckets {
			aggregations = append(aggregations, Aggregation{
				Key:   bucket.Key,
				Field: "category",
				Buckets: []AggBucket{
					{Key: bucket.Key, Count: bucket.DocCount},
				},
			})
		}
	}

	// Brands aggregation
	if brandsAgg, found, _ := result.Aggregations.Terms("brands"); found {
		for _, bucket := range brandsAgg.Buckets {
			aggregations = append(aggregations, Aggregation{
				Key:   bucket.Key,
				Field: "brand",
				Buckets: []AggBucket{
					{Key: bucket.Key, Count: bucket.DocCount},
				},
			})
		}
	}

	totalPages := (result.TotalHits() + int64(pageSize) - 1) / int64(pageSize)

	return &SearchResult{
		Products:     products,
		Pagination:   Pagination{Page: page, PageSize: pageSize, Total: int(result.TotalHits()), TotalPages: int(totalPages)},
		Aggregations: aggregations,
		TookMs:       float64(result.TookMs),
	}, nil
}

// Suggest performs autocomplete suggestions.
func (s *Searcher) Suggest(ctx context.Context, query string, limit int) ([]Suggestion, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	if query == "" {
		return nil, nil
	}

	// Use completion suggester for autocomplete
	suggestionQuery := elastic.NewSuggester().
		Completion("product_suggestions").
		Field("name.autocomplete").
		Prefix(query).
		Size(limit).
		Fuzzy(elastic.NewFuzziness().Fuzziness("AUTO"))

	result, err := s.es.Client().
		Index(s.es.Config().ESIndexName).
		Suggest(suggestionQuery).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("suggest failed: %w", err)
	}

	var suggestions []Suggestion
	if sugg, found, _ := result.Suggesters.Get("product_suggestions"); found {
		for _, entry := range sugg.(*elastic.CompletionSuggest).Entries {
			for _, option := range entry.Options {
				text := option.Text
				// Skip if text is too short
				if len(text) < 2 {
					continue
				}
				suggestions = append(suggestions, Suggestion{
					Text:  text,
					Count: 1,
				})
			}
		}
	}

	return suggestions, nil
}

// Suggestion represents a single autocomplete suggestion.
type Suggestion struct {
	Text  string
	Count int
}

// IndexProduct indexes a product document into Elasticsearch.
func (s *Searcher) IndexProduct(ctx context.Context, product ProductHit) error {
	doc := map[string]interface{}{
		"id":             product.ID,
		"name":           product.Name,
		"description":    product.Description,
		"sku":            product.SKU,
		"category_id":    product.CategoryID,
		"category_ids":   product.CategoryIDs,
		"brand_id":       product.BrandID,
		"brand_name":     product.BrandName,
		"price":          product.Price,
		"compare_at_price": product.CompareAtPrice,
		"cost_price":     product.CostPrice,
		"quantity":       product.Quantity,
		"rating":         product.Rating,
		"review_count":   product.ReviewCount,
		"image_urls":     product.ImageURLs,
		"metadata":       product.Metadata,
		"status":         product.Status,
		"is_featured":    product.IsFeatured,
		"is_active":      product.IsActive,
	}

	_, err := s.es.Client().
		Index().
		Index(s.es.Config().ESIndexName).
		Id(product.ID).
		BodyJson(doc).
		Do(ctx)

	if err != nil {
		return fmt.Errorf("index product failed: %w", err)
	}

	slog.Info("Indexed product", "product_id", product.ID)
	return nil
}

// DeleteProduct deletes a product from the index.
func (s *Searcher) DeleteProduct(ctx context.Context, productID string) error {
	_, err := s.es.Client().
		Delete().
		Index(s.es.Config().ESIndexName).
		Id(productID).
		Do(ctx)

	if err != nil {
		return fmt.Errorf("delete product failed: %w", err)
	}

	slog.Info("Deleted product from index", "product_id", productID)
	return nil
}

// BulkIndexProduct indexes multiple products in bulk.
func (s *Searcher) BulkIndexProduct(ctx context.Context, products []ProductHit) error {
	bulkService := s.es.Client().Bulk().Index(s.es.Config().ESIndexName)

	for _, p := range products {
		doc := map[string]interface{}{
			"id":             p.ID,
			"name":           p.Name,
			"description":    p.Description,
			"sku":            p.SKU,
			"category_id":    p.CategoryID,
			"category_ids":   p.CategoryIDs,
			"brand_id":       p.BrandID,
			"brand_name":     p.BrandName,
			"price":          p.Price,
			"compare_at_price": p.CompareAtPrice,
			"cost_price":     p.CostPrice,
			"quantity":       p.Quantity,
			"rating":         p.Rating,
			"review_count":   p.ReviewCount,
			"image_urls":     p.ImageURLs,
			"metadata":       p.Metadata,
			"status":         p.Status,
			"is_featured":    p.IsFeatured,
			"is_active":      p.IsActive,
		}
		bulkService.Add(elastic.NewBulkIndexRequest().Id(p.ID).Doc(doc))
	}

	response, err := bulkService.Do(ctx)
	if err != nil {
		return fmt.Errorf("bulk index failed: %w", err)
	}

	if response.Errors {
		for _, item := range response.Items {
			for _, err := range item {
				if err != nil {
					slog.Error("Bulk index error", "error", err)
				}
			}
		}
		return fmt.Errorf("bulk index had errors")
	}

	slog.Info("Bulk indexed products", "count", len(products))
	return nil
}

// HealthCheck checks the health of the Elasticsearch cluster.
func (s *Searcher) HealthCheck(ctx context.Context) (string, error) {
	status, err := s.es.Client().Ping(s.es.Config().ESHosts[0]).Do(ctx)
	if err != nil {
		return "", fmt.Errorf("health check failed: %w", err)
	}
	return fmt.Sprintf("Elasticsearch is %s (version: %s)", status.String(), status.Number), nil
}
