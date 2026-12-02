package articledatasource

import (
	"context"
	"net/http"
	"path"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	tfpath "github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	mittwaldv2 "github.com/mittwald/api-client-go/mittwaldv2/generated/clients"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/articleclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/articlev2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiutils"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/providerutil"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &ArticleDataSource{}

func New() datasource.DataSource {
	return &ArticleDataSource{}
}

// DataSource defines the data source implementation.
type ArticleDataSource struct {
	client mittwaldv2.Client
}

func (d *ArticleDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_article"
}

func (d *ArticleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `A data source that selects different articles.

This data source should typically be used in conjunction with the ` + "`mittwald_server`" + ` or ` + "`mittwald_project`" + `
resources to select the respective hosting plan.

**Important:** By default, the filters must match exactly one article. If no articles match, or if multiple articles
match the specified criteria, the data source will return an error with detailed information about the matching
articles to help you refine your filters. Alternatively, you can use the ` + "`select`" + ` block to specify criteria
for choosing one article from multiple matches (e.g., selecting the article with the lowest or highest price).`,

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The ID of the selected article.",
			},
			"filter": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Filter criteria to select the article. All specified criteria must match (AND logic).",
				Attributes: map[string]schema.Attribute{
					"tags": schema.ListAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "A list of tags to filter articles by. Articles must have ALL specified tags (AND logic).",
					},
					"template": schema.ListAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "A list of templates to filter articles by.",
					},
					"orderable": schema.ListAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "A list of orderable statuses to filter articles by.",
					},
					"attributes": schema.MapAttribute{
						ElementType:         types.StringType,
						Optional:            true,
						MarkdownDescription: "A map of attributes to filter articles by. Only articles with matching attribute key-value pairs will be considered. All specified attributes must match.",
					},
					"id": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "A pattern to match against article IDs using glob-style wildcards. Use `*` to match any sequence of characters, `?` to match a single character, and `[...]` for character classes.",
					},
				},
			},
			"select": schema.SingleNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Selection criteria to choose one article when multiple articles match the filter. If not specified and multiple articles match, an error is returned.",
				Attributes: map[string]schema.Attribute{
					"by_price": schema.StringAttribute{
						Optional:            true,
						MarkdownDescription: "Select article by price. Valid values are `lowest` or `highest`.",
					},
				},
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The name of the selected article.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The description of the selected article.",
			},
			"orderable": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The orderable status of the selected article.",
			},
			"price": schema.Float64Attribute{
				Computed:            true,
				MarkdownDescription: "The price of the selected article.",
			},
			"contract_duration_in_month": schema.Float64Attribute{
				Computed:            true,
				MarkdownDescription: "The contract duration of the selected article in months.",
			},
			"machine_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The machine type name of the selected article, if it has one.",
			},
			"attributes": schema.MapAttribute{
				ElementType:         types.StringType,
				Computed:            true,
				MarkdownDescription: "The attributes of the selected article as key-value pairs.",
			},
			"tags": schema.ListAttribute{
				ElementType: types.ObjectType{
					AttrTypes: map[string]attr.Type{
						"name": types.StringType,
						"id":   types.StringType,
					},
				},
				Computed:            true,
				MarkdownDescription: "The tags associated with the selected article.",
			},
		},
	}
}

func (d *ArticleDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = providerutil.ClientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (d *ArticleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataSourceModel
	var filter DataSourceFilterModel
	var selectModel DataSourceSelectModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if !data.Filter.IsNull() {
		resp.Diagnostics.Append(data.Filter.As(ctx, &filter, basetypes.ObjectAsOptions{})...)
	}

	if !data.Select.IsNull() {
		resp.Diagnostics.Append(data.Select.As(ctx, &selectModel, basetypes.ObjectAsOptions{})...)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	filters := d.extractFilterValues(ctx, &filter, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	selector := d.extractSelectValues(&selectModel, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	articles := d.fetchAndFilterArticles(ctx, filters, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	matchedArticle := d.selectOrValidateSingleMatch(articles, filters, selector, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(data.FromAPIModel(matchedArticle)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// articleFilters holds all filter values extracted from the Terraform configuration.
type articleFilters struct {
	tags       []string
	templates  []string
	orderable  []string
	attributes map[string]string
	idPattern  string
}

// articleSelector holds selection criteria for choosing one article from multiple matches.
type articleSelector struct {
	byPrice string
}

// extractFilterValues extracts all filter values from the data model.
func (d *ArticleDataSource) extractFilterValues(ctx context.Context, data *DataSourceFilterModel, diags *diag.Diagnostics) articleFilters {
	filters := articleFilters{
		attributes: make(map[string]string),
	}

	if !data.Tags.IsNull() {
		diags.Append(data.Tags.ElementsAs(ctx, &filters.tags, false)...)
	}

	if !data.Template.IsNull() {
		diags.Append(data.Template.ElementsAs(ctx, &filters.templates, false)...)
	}

	if !data.Orderable.IsNull() {
		diags.Append(data.Orderable.ElementsAs(ctx, &filters.orderable, false)...)
	}

	if !data.Attributes.IsNull() {
		diags.Append(data.Attributes.ElementsAs(ctx, &filters.attributes, false)...)
	}

	if !data.ID.IsNull() {
		filters.idPattern = data.ID.ValueString()
	}

	return filters
}

// extractSelectValues extracts selection criteria from the data model.
func (d *ArticleDataSource) extractSelectValues(data *DataSourceSelectModel, diags *diag.Diagnostics) articleSelector {
	selector := articleSelector{}

	if !data.ByPrice.IsNull() {
		byPrice := data.ByPrice.ValueString()
		if byPrice != "lowest" && byPrice != "highest" {
			diags.AddAttributeError(
				tfpath.Root("select").AtName("by_price"),
				"Invalid select.by_price value",
				"The select.by_price value must be either 'lowest' or 'highest'.",
			)
			return selector
		}
		selector.byPrice = byPrice
	}

	return selector
}

// fetchAndFilterArticles fetches articles from the API and applies client-side filtering.
func (d *ArticleDataSource) fetchAndFilterArticles(ctx context.Context, filters articleFilters, diags *diag.Diagnostics) *[]articlev2.ReadableArticle { //nolint:gocognit // pre-existing; split up when touched
	var articles []articlev2.ReadableArticle

	articleClient := d.client.Article()

	if filters.idPattern != "" && !strings.Contains(filters.idPattern, "*") {
		getReq := articleclientv2.GetArticleRequest{ArticleID: filters.idPattern}
		article, _, err := articleClient.GetArticle(ctx, getReq)
		if err != nil {
			diags.AddError("Failed to get article by ID", err.Error())
			return nil
		}

		articles = []articlev2.ReadableArticle{*article}
	} else {
		var err error
		articles, err = apiutils.FetchAllPages(ctx, 100, func(ctx context.Context, limit, page int64) (*[]articlev2.ReadableArticle, *http.Response, error) {
			return articleClient.ListArticles(ctx, d.buildListArticlesRequest(filters, limit, page))
		})
		if err != nil {
			diags.AddError("Failed to list articles", err.Error())
			return nil
		}
	}

	if len(articles) == 0 {
		diags.AddError(
			"No matching article found",
			"No article matched the specified filter criteria. Please check your filter values and try again.",
		)
		return nil
	}

	if len(filters.tags) > 0 {
		articles = d.applyTagFiltering(articles, filters.tags, diags)
		if articles == nil {
			return nil
		}
	}

	if len(filters.attributes) > 0 {
		articles = d.applyAttributeFiltering(articles, filters.attributes, diags)
		if articles == nil {
			return nil
		}
	}

	if filters.idPattern != "" {
		articles = d.applyIDPatternFiltering(articles, filters.idPattern, diags)
	}

	return &articles
}

// buildListArticlesRequest builds the API request from filter values, page size, and page number.
func (d *ArticleDataSource) buildListArticlesRequest(filters articleFilters, limit, page int64) articleclientv2.ListArticlesRequest {
	listReq := articleclientv2.ListArticlesRequest{
		Limit: &limit,
		Page:  &page,
	}

	if len(filters.templates) > 0 {
		listReq.TemplateNames = filters.templates
	}

	if len(filters.orderable) > 0 {
		orderableItems := make([]articleclientv2.ListArticlesRequestQueryOrderableItem, 0, len(filters.orderable))
		for _, orderable := range filters.orderable {
			orderableItems = append(orderableItems, articleclientv2.ListArticlesRequestQueryOrderableItem(orderable))
		}
		listReq.Orderable = orderableItems
	}

	return listReq
}

// applyTagFiltering filters articles based on tags using AND logic.
func (d *ArticleDataSource) applyTagFiltering(articles []articlev2.ReadableArticle, filterTags []string, diags *diag.Diagnostics) []articlev2.ReadableArticle {
	filteredArticles := make([]articlev2.ReadableArticle, 0)
	for _, article := range articles {
		if matchesTagFilters(article, filterTags) {
			filteredArticles = append(filteredArticles, article)
		}
	}

	if len(filteredArticles) == 0 {
		diags.AddError(
			"No matching article found",
			"No article matched the specified filter criteria. Please check your filter values and try again.",
		)
		return nil
	}

	return filteredArticles
}

// applyAttributeFiltering filters articles based on attribute key-value pairs.
func (d *ArticleDataSource) applyAttributeFiltering(articles []articlev2.ReadableArticle, filterAttributes map[string]string, diags *diag.Diagnostics) []articlev2.ReadableArticle {
	filteredArticles := make([]articlev2.ReadableArticle, 0)
	for _, article := range articles {
		if matchesAttributeFilters(article, filterAttributes) {
			filteredArticles = append(filteredArticles, article)
		}
	}

	if len(filteredArticles) == 0 {
		diags.AddError(
			"No matching article found",
			"No article matched the specified filter criteria. Please check your filter values and try again.",
		)
		return nil
	}

	return filteredArticles
}

// applyIDPatternFiltering filters articles based on ID pattern matching.
func (d *ArticleDataSource) applyIDPatternFiltering(articles []articlev2.ReadableArticle, pattern string, diags *diag.Diagnostics) []articlev2.ReadableArticle {
	filteredArticles := make([]articlev2.ReadableArticle, 0)
	for _, article := range articles {
		if matchesIDPattern(article, pattern) {
			filteredArticles = append(filteredArticles, article)
		}
	}

	if len(filteredArticles) == 0 {
		diags.AddError(
			"No matching article found",
			"No article matched the specified filter criteria. Please check your filter values and try again.",
		)
		return nil
	}

	return filteredArticles
}

// selectOrValidateSingleMatch either applies selection criteria or validates that exactly one article matched.
func (d *ArticleDataSource) selectOrValidateSingleMatch(articles *[]articlev2.ReadableArticle, filters articleFilters, selector articleSelector, diags *diag.Diagnostics) articlev2.ReadableArticle {
	if articles == nil || len(*articles) == 0 {
		return articlev2.ReadableArticle{}
	}

	if len(*articles) == 1 {
		return (*articles)[0]
	}

	// Multiple articles matched - try to apply selection criteria
	if selector.byPrice != "" {
		return selectByPrice(*articles, selector.byPrice)
	}

	// No selection criteria specified - error on multiple matches
	diags.AddError(
		"Multiple articles matched",
		formatMultipleMatchesError(*articles, filters.tags, filters.templates, filters.orderable, filters.attributes, filters.idPattern),
	)
	return articlev2.ReadableArticle{}
}

// selectByPrice selects an article based on price (lowest or highest).
func selectByPrice(articles []articlev2.ReadableArticle, criterion string) articlev2.ReadableArticle {
	if len(articles) == 0 {
		return articlev2.ReadableArticle{}
	}

	selected := articles[0]
	selectedPrice := getArticlePrice(selected)

	for _, article := range articles[1:] {
		price := getArticlePrice(article)
		if criterion == "lowest" && price < selectedPrice {
			selected = article
			selectedPrice = price
		} else if criterion == "highest" && price > selectedPrice {
			selected = article
			selectedPrice = price
		}
	}

	return selected
}

// getArticlePrice returns the price of an article, defaulting to 0 if not set.
func getArticlePrice(article articlev2.ReadableArticle) float64 {
	if article.Price != nil {
		return *article.Price
	}
	return 0
}

// matchesTagFilters checks if an article has all the specified tags (AND logic).
func matchesTagFilters(article articlev2.ReadableArticle, filterTags []string) bool {
	articleTagNames := make(map[string]bool)
	for _, tag := range article.Tags {
		if tag.Name != nil {
			articleTagNames[*tag.Name] = true
		}
	}

	for _, requiredTag := range filterTags {
		if !articleTagNames[requiredTag] {
			return false
		}
	}

	return true
}

// matchesAttributeFilters checks if an article matches the given attribute filters.
func matchesAttributeFilters(article articlev2.ReadableArticle, filterAttributes map[string]string) bool {
	articleAttrs := make(map[string]string)
	for _, a := range article.Attributes {
		if a.Value != nil {
			articleAttrs[a.Key] = *a.Value
		} else {
			articleAttrs[a.Key] = ""
		}
	}

	for key, value := range filterAttributes {
		articleValue, exists := articleAttrs[key]
		if !exists || articleValue != value {
			return false
		}
	}

	return true
}

// matchesIDPattern checks if an article's ID matches the given pattern.
// The pattern supports glob-style wildcard matching where '*' matches any sequence of characters.
func matchesIDPattern(article articlev2.ReadableArticle, pattern string) bool {
	matched, err := path.Match(pattern, article.ArticleId)
	if err != nil {
		return false
	}
	return matched
}
