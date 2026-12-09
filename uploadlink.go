// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package chunkify

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/chunkifydev/chunkify-go/internal/apijson"
	"github.com/chunkifydev/chunkify-go/internal/apiquery"
	"github.com/chunkifydev/chunkify-go/internal/requestconfig"
	"github.com/chunkifydev/chunkify-go/option"
	"github.com/chunkifydev/chunkify-go/packages/pagination"
	"github.com/chunkifydev/chunkify-go/packages/param"
	"github.com/chunkifydev/chunkify-go/packages/respjson"
	"github.com/chunkifydev/chunkify-go/shared/constant"
)

// UploadLinkService contains methods and other services that help with interacting
// with the chunkify API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewUploadLinkService] method instead.
type UploadLinkService struct {
	Options []option.RequestOption
}

// NewUploadLinkService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewUploadLinkService(opts ...option.RequestOption) (r UploadLinkService) {
	r = UploadLinkService{}
	r.Options = opts
	return
}

// Create an upload link for the Project. Visitors of the allowed websites can then
// upload videos through it without an API token, and each upload creates an Asset
// with the Project's settings.
func (r *UploadLinkService) New(ctx context.Context, body UploadLinkNewParams, opts ...option.RequestOption) (res *UploadLink, err error) {
	var env UploadLinkNewResponseEnvelope
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "upload-links"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Data
	return res, nil
}

// Retrieve an upload link with its limits and the number of uploads it has
// started.
func (r *UploadLinkService) Get(ctx context.Context, uploadLinkID string, opts ...option.RequestOption) (res *UploadLink, err error) {
	var env UploadLinkGetResponseEnvelope
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if uploadLinkID == "" {
		err = errors.New("missing required uploadLinkId parameter")
		return nil, err
	}
	path := fmt.Sprintf("upload-links/%s", uploadLinkID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Data
	return res, nil
}

// Update an upload link's settings. Changes apply to new uploads; uploads already
// started are not affected.
func (r *UploadLinkService) Update(ctx context.Context, uploadLinkID string, body UploadLinkUpdateParams, opts ...option.RequestOption) (err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if uploadLinkID == "" {
		err = errors.New("missing required uploadLinkId parameter")
		return err
	}
	path := fmt.Sprintf("upload-links/%s", uploadLinkID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, nil, opts...)
	return err
}

// List the upload links in the Project, newest first.
func (r *UploadLinkService) List(ctx context.Context, query UploadLinkListParams, opts ...option.RequestOption) (res *pagination.PaginatedResults[UploadLink], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "upload-links"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// List the upload links in the Project, newest first.
func (r *UploadLinkService) ListAutoPaging(ctx context.Context, query UploadLinkListParams, opts ...option.RequestOption) *pagination.PaginatedResultsAutoPager[UploadLink] {
	return pagination.NewPaginatedResultsAutoPager(r.List(ctx, query, opts...))
}

// Delete an upload link. Its URL stops accepting uploads immediately. Assets and
// Uploads already created through it are kept.
func (r *UploadLinkService) Delete(ctx context.Context, uploadLinkID string, opts ...option.RequestOption) (err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if uploadLinkID == "" {
		err = errors.New("missing required uploadLinkId parameter")
		return err
	}
	path := fmt.Sprintf("upload-links/%s", uploadLinkID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// A public link that lets visitors of your website upload videos to the Project
// without an API token. Each upload creates an Asset within the link's limits.
type UploadLink struct {
	// Unique upload link ID. The public upload URL ends with this ID.
	ID string `json:"id" api:"required"`
	// Origins of the websites that can use the upload link, such as
	// https://example.com.
	AllowedOrigins []string `json:"allowed_origins" api:"required"`
	// When the upload link was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the upload link accepts new uploads.
	Enabled bool `json:"enabled" api:"required"`
	// When the upload link stops accepting uploads, or null if it does not expire.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// Whether Assets created through the link start with public playback off.
	HoldForReview bool `json:"hold_for_review" api:"required"`
	// Longest accepted video, in seconds, or null when there is no duration limit.
	MaxDurationSeconds int64 `json:"max_duration_seconds" api:"required"`
	// Largest accepted file, in bytes, or null when only the plan's file size limit
	// applies.
	MaxFileSizeBytes int64 `json:"max_file_size_bytes" api:"required"`
	// Total uploads accepted over the link's lifetime, or null when there is no total
	// limit.
	MaxUploads int64 `json:"max_uploads" api:"required"`
	// Label of the upload link.
	Name string `json:"name" api:"required"`
	// When the upload link was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Number of uploads started through the link since it was created.
	UploadsCount int64 `json:"uploads_count" api:"required"`
	// Uploads accepted in any 24-hour period.
	UploadsPerDay int64 `json:"uploads_per_day" api:"required"`
	// Uploads accepted in any one-hour period.
	UploadsPerHour int64 `json:"uploads_per_hour" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		AllowedOrigins     respjson.Field
		CreatedAt          respjson.Field
		Enabled            respjson.Field
		ExpiresAt          respjson.Field
		HoldForReview      respjson.Field
		MaxDurationSeconds respjson.Field
		MaxFileSizeBytes   respjson.Field
		MaxUploads         respjson.Field
		Name               respjson.Field
		UpdatedAt          respjson.Field
		UploadsCount       respjson.Field
		UploadsPerDay      respjson.Field
		UploadsPerHour     respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UploadLink) RawJSON() string { return r.JSON.raw }
func (r *UploadLink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UploadLinkNewParams struct {
	// AllowedOrigins specifies the websites that can use the upload link, as origins
	// such as https://example.com. Provide 1 to 20 origins, without a path. Each
	// subdomain and port is a separate origin. Origins must use HTTPS, except
	// localhost. Requests from other websites are refused. This limits reuse of the
	// link and is not an access control.
	AllowedOrigins []string `json:"allowed_origins,omitzero" api:"required"`
	// Name specifies a label for the upload link, shown in the dashboard. Use 1 to 128
	// characters.
	Name string `json:"name" api:"required"`
	// Enabled specifies whether the upload link accepts new uploads. Defaults to true.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// ExpiresAt specifies when the upload link stops accepting uploads. Omit for a
	// link that does not expire.
	ExpiresAt param.Opt[time.Time] `json:"expires_at,omitzero" format:"date-time"`
	// HoldForReview specifies whether Assets created through the link start with
	// public playback off, so their embed does not play until you turn public playback
	// on. Defaults to false.
	HoldForReview param.Opt[bool] `json:"hold_for_review,omitzero"`
	// MaxDurationSeconds specifies the longest video the upload link accepts, in
	// seconds. The duration is checked when the upload completes; a longer video fails
	// the upload and no Asset is created.
	MaxDurationSeconds param.Opt[int64] `json:"max_duration_seconds,omitzero"`
	// MaxFileSizeBytes specifies the largest file the upload link accepts, in bytes.
	// Defaults to the plan's file size limit, which always applies.
	MaxFileSizeBytes param.Opt[int64] `json:"max_file_size_bytes,omitzero"`
	// MaxUploads specifies the total number of uploads the link accepts over its
	// lifetime. Omit for no total limit.
	MaxUploads param.Opt[int64] `json:"max_uploads,omitzero"`
	// UploadsPerDay specifies how many uploads the link accepts in any 24-hour period.
	// Accepts 1 to 100000. Defaults to 50.
	UploadsPerDay param.Opt[int64] `json:"uploads_per_day,omitzero"`
	// UploadsPerHour specifies how many uploads the link accepts in any one-hour
	// period. Accepts 1 to 10000. Defaults to 10.
	UploadsPerHour param.Opt[int64] `json:"uploads_per_hour,omitzero"`
	paramObj
}

func (r UploadLinkNewParams) MarshalJSON() (data []byte, err error) {
	type shadow UploadLinkNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UploadLinkNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response containing one upload link.
type UploadLinkNewResponseEnvelope struct {
	// The requested upload link.
	Data UploadLink `json:"data" api:"required"`
	// Status of the API request. Always success for this response.
	Status constant.Success `json:"status" default:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UploadLinkNewResponseEnvelope) RawJSON() string { return r.JSON.raw }
func (r *UploadLinkNewResponseEnvelope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response containing one upload link.
type UploadLinkGetResponseEnvelope struct {
	// The requested upload link.
	Data UploadLink `json:"data" api:"required"`
	// Status of the API request. Always success for this response.
	Status constant.Success `json:"status" default:"success"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UploadLinkGetResponseEnvelope) RawJSON() string { return r.JSON.raw }
func (r *UploadLinkGetResponseEnvelope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UploadLinkUpdateParams struct {
	// ExpiresAt specifies when the upload link stops accepting uploads. Set null to
	// remove the expiry.
	ExpiresAt param.Opt[time.Time] `json:"expires_at,omitzero" format:"date-time"`
	// MaxDurationSeconds specifies the longest video the upload link accepts, in
	// seconds. The duration is checked when the upload completes; a longer video fails
	// the upload and no Asset is created. Set null to remove the limit.
	MaxDurationSeconds param.Opt[int64] `json:"max_duration_seconds,omitzero"`
	// MaxFileSizeBytes specifies the largest file the upload link accepts, in bytes.
	// Defaults to the plan's file size limit, which always applies. Set null to remove
	// the limit.
	MaxFileSizeBytes param.Opt[int64] `json:"max_file_size_bytes,omitzero"`
	// MaxUploads specifies the total number of uploads the link accepts over its
	// lifetime. Set null to remove the limit.
	MaxUploads param.Opt[int64] `json:"max_uploads,omitzero"`
	// Enabled specifies whether the upload link accepts new uploads.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	// HoldForReview specifies whether Assets created through the link start with
	// public playback off, so their embed does not play until you turn public playback
	// on. Changing it does not affect Assets already created.
	HoldForReview param.Opt[bool] `json:"hold_for_review,omitzero"`
	// Name specifies a label for the upload link, shown in the dashboard. Use 1 to 128
	// characters.
	Name param.Opt[string] `json:"name,omitzero"`
	// UploadsPerDay specifies how many uploads the link accepts in any 24-hour period.
	// Accepts 1 to 100000.
	UploadsPerDay param.Opt[int64] `json:"uploads_per_day,omitzero"`
	// UploadsPerHour specifies how many uploads the link accepts in any one-hour
	// period. Accepts 1 to 10000.
	UploadsPerHour param.Opt[int64] `json:"uploads_per_hour,omitzero"`
	// AllowedOrigins specifies the websites that can use the upload link, as origins
	// such as https://example.com. Provide 1 to 20 origins, without a path. Each
	// subdomain and port is a separate origin. Origins must use HTTPS, except
	// localhost. Requests from other websites are refused. This limits reuse of the
	// link and is not an access control.
	AllowedOrigins []string `json:"allowed_origins,omitzero"`
	paramObj
}

func (r UploadLinkUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow UploadLinkUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UploadLinkUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UploadLinkListParams struct {
	// Limit specifies the maximum number of results to return. Accepts 1 to 100.
	// Defaults to 100.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Offset specifies the number of results to skip. Must be at least 0. Defaults
	// to 0.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [UploadLinkListParams]'s query parameters as `url.Values`.
func (r UploadLinkListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
