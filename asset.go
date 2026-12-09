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
	"github.com/chunkifydev/chunkify-go/shared"
	"github.com/chunkifydev/chunkify-go/shared/constant"
)

// Automatic video-on-demand Assets and independent H.264 MP4 static renditions.
//
// AssetService contains methods and other services that help with interacting with
// the chunkify API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAssetService] method instead.
type AssetService struct {
	Options []option.RequestOption
	// Automatic video-on-demand Assets and independent H.264 MP4 static renditions.
	Outputs AssetOutputService
	// Automatic video-on-demand Assets and independent H.264 MP4 static renditions.
	Workflow AssetWorkflowService
}

// NewAssetService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAssetService(opts ...option.RequestOption) (r AssetService) {
	r = AssetService{}
	r.Options = opts
	r.Outputs = NewAssetOutputService(opts...)
	r.Workflow = NewAssetWorkflowService(opts...)
	return
}

// Create an Asset from a video Source to prepare it for streaming. Processing
// starts asynchronously, and the Asset is returned while it is preparing.
func (r *AssetService) New(ctx context.Context, body AssetNewParams, opts ...option.RequestOption) (res *Asset, err error) {
	var env AssetNewResponseEnvelope
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	path := "assets"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Data
	return res, nil
}

// Retrieve an Asset with its status, source metadata, and its streaming, static,
// poster, and timeline outputs, including their delivery URLs.
func (r *AssetService) Get(ctx context.Context, assetID string, opts ...option.RequestOption) (res *Asset, err error) {
	var env AssetGetResponseEnvelope
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	if assetID == "" {
		err = errors.New("missing required assetId parameter")
		return nil, err
	}
	path := fmt.Sprintf("assets/%s", assetID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &env, opts...)
	if err != nil {
		return nil, err
	}
	res = &env.Data
	return res, nil
}

// Update an Asset's title, metadata, or whether its preview can be watched without
// an API token. Omitted fields remain unchanged.
func (r *AssetService) Update(ctx context.Context, assetID string, body AssetUpdateParams, opts ...option.RequestOption) (err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if assetID == "" {
		err = errors.New("missing required assetId parameter")
		return err
	}
	path := fmt.Sprintf("assets/%s", assetID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, nil, opts...)
	return err
}

// List Assets in the Project, newest first by default. Filter by status, Source,
// Storage, metadata, or creation date, and search by ID or title.
func (r *AssetService) List(ctx context.Context, query AssetListParams, opts ...option.RequestOption) (res *pagination.PaginatedResults[Asset], err error) {
	var raw *http.Response
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "assets"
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

// List Assets in the Project, newest first by default. Filter by status, Source,
// Storage, metadata, or creation date, and search by ID or title.
func (r *AssetService) ListAutoPaging(ctx context.Context, query AssetListParams, opts ...option.RequestOption) *pagination.PaginatedResultsAutoPager[Asset] {
	return pagination.NewPaginatedResultsAutoPager(r.List(ctx, query, opts...))
}

// Delete an Asset after all processing finishes. Its streaming and static files
// remain in your Storage unless delete_files is true.
func (r *AssetService) Delete(ctx context.Context, assetID string, body AssetDeleteParams, opts ...option.RequestOption) (err error) {
	var preClientOpts = []option.RequestOption{requestconfig.WithProjectAccessTokenSecurity()}
	opts = slices.Concat(preClientOpts, r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if assetID == "" {
		err = errors.New("missing required assetId parameter")
		return err
	}
	path := fmt.Sprintf("assets/%s", assetID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

type Asset struct {
	// Unique Asset ID.
	ID string `json:"id" api:"required"`
	// Whether the Asset can accept new static rendition requests. Creation can still
	// fail if the original video is no longer accessible.
	CanAddStaticRenditions bool `json:"can_add_static_renditions" api:"required"`
	// When the Asset was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Maximum streaming resolution selected at creation. Does not limit static
	// renditions.
	//
	// Any of "1080p", "2160p".
	MaxResolution AssetMaxResolution `json:"max_resolution" api:"required"`
	// String metadata attached to the Asset.
	Metadata map[string]string `json:"metadata" api:"required"`
	// Minimum streaming resolution selected at creation. auto means no minimum;
	// smaller sources are not upscaled.
	//
	// Any of "auto", "240p", "360p", "540p", "720p", "1080p", "1440p", "2160p".
	MinResolution AssetMinResolution `json:"min_resolution" api:"required"`
	// Whether HLS playback is available, including while the Asset is preparing.
	PlaybackReady bool `json:"playback_ready" api:"required"`
	// Allow public playback without an API token, through the public preview page and
	// embeds. Does not control CDN or static download access. Disabling it does not
	// revoke signed URLs already issued.
	PublicPlayback bool `json:"public_playback" api:"required"`
	// Original media metadata saved at Asset creation and preserved after Source
	// deletion.
	SourceMetadata AssetSourceMetadata `json:"source_metadata" api:"required"`
	// Status specifies the Asset preparation state. ready means the video is prepared
	// for playback, with its poster and timeline previews available. Static renditions
	// and captions have independent statuses.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetStatus `json:"status" api:"required"`
	// ID of the output Storage.
	StorageID string `json:"storage_id" api:"required"`
	// Asset title.
	Title string `json:"title" api:"required"`
	// When the Asset was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Selected Workflow ID, or null.
	WorkflowID string `json:"workflow_id" api:"required"`
	// Pinned Workflow revision, or null.
	WorkflowRevision int64 `json:"workflow_revision" api:"required"`
	// Unsigned CDN URL of the HLS master playlist. Available when playback_ready is
	// true and Storage has a CDN URL.
	CdnURL string `json:"cdn_url" format:"uri"`
	// CreatedByTokenId specifies the Project token used to create the resource. It
	// remains set after the token is revoked. Omitted for dashboard requests, MCP
	// OAuth connections, Workflow actions, and unknown creators.
	CreatedByTokenID string `json:"created_by_token_id"`
	// CreatedByUserId specifies the team member who created the resource. Omitted for
	// Workflow actions, unknown creators, and deleted accounts.
	CreatedByUserID string `json:"created_by_user_id"`
	// CreatedVia specifies how the resource was created: api for API requests,
	// dashboard for the Chunkify dashboard, mcp for MCP clients, workflow for Workflow
	// actions, and upload_link for public uploads through an upload link. Omitted when
	// the creator is unknown.
	//
	// Any of "api", "dashboard", "mcp", "workflow", "upload_link".
	CreatedVia shared.CreatedVia `json:"created_via"`
	Error      AssetError        `json:"error"`
	// When managed outputs expire, 24 hours after readiness. Omitted for
	// customer-connected Storage.
	ExpiresAt time.Time `json:"expires_at" format:"date-time"`
	// Path of the HLS master playlist in Storage. Available when playback_ready is
	// true.
	PlaybackPath string `json:"playback_path"`
	// When HLS playback first became available.
	PlaybackReadyAt time.Time `json:"playback_ready_at" format:"date-time"`
	// Poster image, available once generated.
	Poster AssetPoster `json:"poster"`
	// Public HLS preview URL. Available when playback_ready and public_playback are
	// true. No API token is required.
	PreviewURL string `json:"preview_url" format:"uri"`
	// When all required Asset outputs finished processing.
	ReadyAt time.Time `json:"ready_at" format:"date-time"`
	// Size specifies the total bytes of available streaming, playback preview, poster,
	// and timeline files. Excludes static renditions. Omitted until the Asset is
	// ready.
	Size int64 `json:"size"`
	// Original Source ID. Omitted after Source deletion.
	SourceID string `json:"source_id"`
	// Timeline thumbnails. The WebVTT file maps video timestamps to image URLs and
	// crop coordinates.
	TimelinePreviews AssetTimelinePreviews `json:"timeline_previews"`
	// UploadLinkId specifies the upload link the video was uploaded through, such as
	// from a video field in a website form. Compare it with your link's ID to check
	// that a submitted Asset ID came from your form. Omitted for Assets created any
	// other way, and after the link is deleted.
	UploadLinkID string `json:"upload_link_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		CanAddStaticRenditions respjson.Field
		CreatedAt              respjson.Field
		MaxResolution          respjson.Field
		Metadata               respjson.Field
		MinResolution          respjson.Field
		PlaybackReady          respjson.Field
		PublicPlayback         respjson.Field
		SourceMetadata         respjson.Field
		Status                 respjson.Field
		StorageID              respjson.Field
		Title                  respjson.Field
		UpdatedAt              respjson.Field
		WorkflowID             respjson.Field
		WorkflowRevision       respjson.Field
		CdnURL                 respjson.Field
		CreatedByTokenID       respjson.Field
		CreatedByUserID        respjson.Field
		CreatedVia             respjson.Field
		Error                  respjson.Field
		ExpiresAt              respjson.Field
		PlaybackPath           respjson.Field
		PlaybackReadyAt        respjson.Field
		Poster                 respjson.Field
		PreviewURL             respjson.Field
		ReadyAt                respjson.Field
		Size                   respjson.Field
		SourceID               respjson.Field
		TimelinePreviews       respjson.Field
		UploadLinkID           respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Asset) RawJSON() string { return r.JSON.raw }
func (r *Asset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Maximum streaming resolution selected at creation. Does not limit static
// renditions.
type AssetMaxResolution string

const (
	AssetMaxResolution1080p AssetMaxResolution = "1080p"
	AssetMaxResolution2160p AssetMaxResolution = "2160p"
)

// Minimum streaming resolution selected at creation. auto means no minimum;
// smaller sources are not upscaled.
type AssetMinResolution string

const (
	AssetMinResolutionAuto  AssetMinResolution = "auto"
	AssetMinResolution240p  AssetMinResolution = "240p"
	AssetMinResolution360p  AssetMinResolution = "360p"
	AssetMinResolution540p  AssetMinResolution = "540p"
	AssetMinResolution720p  AssetMinResolution = "720p"
	AssetMinResolution1080p AssetMinResolution = "1080p"
	AssetMinResolution1440p AssetMinResolution = "1440p"
	AssetMinResolution2160p AssetMinResolution = "2160p"
)

// Resolved action inputs. Only fields relevant to the action type are included.
type AssetActionInput struct {
	// LanguageCode specifies the target language for the translated subtitle track,
	// such as en or fr. The same code appears in the caption and HLS manifest.
	//
	// Any of "en", "fr", "es", "de", "it", "pt", "nl", "ja", "ko", "zh", "ar", "hi",
	// "ru", "tr", "pl", "sv".
	LanguageCode AssetActionInputLanguageCode `json:"language_code"`
	// Resolution specifies the H.264 MP4 output resolution. highest selects the
	// largest supported output without upscaling. Hobby supports up to 1080p; other
	// plans support up to 2160p. Streaming resolution limits do not apply.
	//
	// Any of "highest", "240p", "360p", "480p", "540p", "720p", "1080p", "1440p",
	// "2160p".
	Resolution AssetActionInputResolution `json:"resolution"`
	// ID of the original caption to translate. Included only for translation actions.
	SourceCaptionID string `json:"source_caption_id"`
	// Thumbnail settings. Included only for create_thumbnails actions.
	Thumbnails WorkflowThumbnail `json:"thumbnails"`
	// TranscriptId specifies the original transcript consumed by caption publication.
	// Omitted for actions without a transcript input.
	TranscriptID string `json:"transcript_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LanguageCode    respjson.Field
		Resolution      respjson.Field
		SourceCaptionID respjson.Field
		Thumbnails      respjson.Field
		TranscriptID    respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetActionInput) RawJSON() string { return r.JSON.raw }
func (r *AssetActionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LanguageCode specifies the target language for the translated subtitle track,
// such as en or fr. The same code appears in the caption and HLS manifest.
type AssetActionInputLanguageCode string

const (
	AssetActionInputLanguageCodeEn AssetActionInputLanguageCode = "en"
	AssetActionInputLanguageCodeFr AssetActionInputLanguageCode = "fr"
	AssetActionInputLanguageCodeEs AssetActionInputLanguageCode = "es"
	AssetActionInputLanguageCodeDe AssetActionInputLanguageCode = "de"
	AssetActionInputLanguageCodeIt AssetActionInputLanguageCode = "it"
	AssetActionInputLanguageCodePt AssetActionInputLanguageCode = "pt"
	AssetActionInputLanguageCodeNl AssetActionInputLanguageCode = "nl"
	AssetActionInputLanguageCodeJa AssetActionInputLanguageCode = "ja"
	AssetActionInputLanguageCodeKo AssetActionInputLanguageCode = "ko"
	AssetActionInputLanguageCodeZh AssetActionInputLanguageCode = "zh"
	AssetActionInputLanguageCodeAr AssetActionInputLanguageCode = "ar"
	AssetActionInputLanguageCodeHi AssetActionInputLanguageCode = "hi"
	AssetActionInputLanguageCodeRu AssetActionInputLanguageCode = "ru"
	AssetActionInputLanguageCodeTr AssetActionInputLanguageCode = "tr"
	AssetActionInputLanguageCodePl AssetActionInputLanguageCode = "pl"
	AssetActionInputLanguageCodeSv AssetActionInputLanguageCode = "sv"
)

// Resolution specifies the H.264 MP4 output resolution. highest selects the
// largest supported output without upscaling. Hobby supports up to 1080p; other
// plans support up to 2160p. Streaming resolution limits do not apply.
type AssetActionInputResolution string

const (
	AssetActionInputResolutionHighest AssetActionInputResolution = "highest"
	AssetActionInputResolution240p    AssetActionInputResolution = "240p"
	AssetActionInputResolution360p    AssetActionInputResolution = "360p"
	AssetActionInputResolution480p    AssetActionInputResolution = "480p"
	AssetActionInputResolution540p    AssetActionInputResolution = "540p"
	AssetActionInputResolution720p    AssetActionInputResolution = "720p"
	AssetActionInputResolution1080p   AssetActionInputResolution = "1080p"
	AssetActionInputResolution1440p   AssetActionInputResolution = "1440p"
	AssetActionInputResolution2160p   AssetActionInputResolution = "2160p"
)

// Reference to the output created or reused by a completed action.
type AssetActionResult struct {
	// ID of the caption, static rendition, or thumbnail request produced by the
	// action.
	OutputID string `json:"output_id" api:"required"`
	// Type of output referenced by output_id. Caption generation and translation both
	// produce caption outputs.
	//
	// Any of "caption", "static_rendition", "thumbnail", "transcript".
	OutputType AssetActionResultOutputType `json:"output_type" api:"required"`
	// Whether the action reused an existing output instead of creating one.
	Reused bool `json:"reused" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		OutputID    respjson.Field
		OutputType  respjson.Field
		Reused      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetActionResult) RawJSON() string { return r.JSON.raw }
func (r *AssetActionResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type of output referenced by output_id. Caption generation and translation both
// produce caption outputs.
type AssetActionResultOutputType string

const (
	AssetActionResultOutputTypeCaption         AssetActionResultOutputType = "caption"
	AssetActionResultOutputTypeStaticRendition AssetActionResultOutputType = "static_rendition"
	AssetActionResultOutputTypeThumbnail       AssetActionResultOutputType = "thumbnail"
	AssetActionResultOutputTypeTranscript      AssetActionResultOutputType = "transcript"
)

// Current action status. pending means accepted; running means executing; waiting
// means awaiting Asset readiness or an output. completed, failed, skipped, and
// cancelled are terminal states.
type AssetActionStatus string

const (
	AssetActionStatusPending   AssetActionStatus = "pending"
	AssetActionStatusRunning   AssetActionStatus = "running"
	AssetActionStatusWaiting   AssetActionStatus = "waiting"
	AssetActionStatusCompleted AssetActionStatus = "completed"
	AssetActionStatusFailed    AssetActionStatus = "failed"
	AssetActionStatusSkipped   AssetActionStatus = "skipped"
	AssetActionStatusCancelled AssetActionStatus = "cancelled"
)

// The action performed: create a static rendition, generate an original transcript
// or captions, translate a caption, or generate thumbnails.
type AssetActionType string

const (
	AssetActionTypeCreateStaticRendition AssetActionType = "create_static_rendition"
	AssetActionTypeCreateCaption         AssetActionType = "create_caption"
	AssetActionTypeCreateTranscript      AssetActionType = "create_transcript"
	AssetActionTypeTranslateCaption      AssetActionType = "translate_caption"
	AssetActionTypeCreateThumbnails      AssetActionType = "create_thumbnails"
)

type AssetCaption struct {
	// Unique Asset output ID, prefixed with aop\_.
	ID string `json:"id" api:"required"`
	// Caption processing status.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetCaptionStatus `json:"status" api:"required"`
	// Time this caption output was requested.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Reason caption processing failed.
	Error shared.AssetOutputError `json:"error"`
	// Primary language of this subtitle track, such as en or fr. Omitted when no
	// speech was detected or processing has not finished.
	LanguageCode string `json:"language_code"`
	// Subtitle media playlist path in Storage. Available when speech was detected.
	PlaylistPath string `json:"playlist_path"`
	// Combined subtitle playlist and WebVTT size in bytes. Available when ready.
	Size int64 `json:"size"`
	// ID of the caption track translated to create this track. Omitted for speech
	// transcription.
	SourceCaptionID string `json:"source_caption_id"`
	// TranscriptId identifies the original-language transcript used to generate this
	// caption. Omitted for translated captions.
	TranscriptID string `json:"transcript_id"`
	// WebVTT subtitle segment path in Storage. Available when speech was detected.
	VttPath string `json:"vtt_path"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		Status          respjson.Field
		CreatedAt       respjson.Field
		Error           respjson.Field
		LanguageCode    respjson.Field
		PlaylistPath    respjson.Field
		Size            respjson.Field
		SourceCaptionID respjson.Field
		TranscriptID    respjson.Field
		VttPath         respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetCaption) RawJSON() string { return r.JSON.raw }
func (r *AssetCaption) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Caption processing status.
type AssetCaptionStatus string

const (
	AssetCaptionStatusPreparing AssetCaptionStatus = "preparing"
	AssetCaptionStatusReady     AssetCaptionStatus = "ready"
	AssetCaptionStatusFailed    AssetCaptionStatus = "failed"
	AssetCaptionStatusExpired   AssetCaptionStatus = "expired"
)

// An Asset-owned caption output and its canonical resource details.
type AssetCaptionOutput struct {
	// Id identifies the Asset output, prefixed with aop\_. The type field identifies
	// the output kind.
	ID string `json:"id" api:"required"`
	// AssetId identifies the owning Asset.
	AssetID string `json:"asset_id" api:"required"`
	// Details contains the canonical typed output resource, including its available
	// delivery fields.
	Details AssetCaption `json:"details" api:"required"`
	// Status specifies the output processing state. Expired means temporary output
	// files are no longer available.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetOutputStatus `json:"status" api:"required"`
	// Type identifies the output kind.
	Type constant.Caption `json:"type" default:"caption"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AssetID     respjson.Field
		Details     respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetCaptionOutput) RawJSON() string { return r.JSON.raw }
func (r *AssetCaptionOutput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create an Asset-owned caption output.
//
// The properties Params, Type are required.
type AssetCaptionOutputCreateParams struct {
	// Params specifies the settings for this output type.
	Params AssetCaptionOutputParams `json:"params" api:"required"`
	// Type specifies the output kind to create.
	//
	// This field can be elided, and will marshal its zero value as "caption".
	Type constant.Caption `json:"type" default:"caption"`
	paramObj
}

func (r AssetCaptionOutputCreateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetCaptionOutputCreateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetCaptionOutputCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for original captions or a translation of an existing caption on this
// Asset.
type AssetCaptionOutputParams struct {
	// SourceCaptionId specifies the caption on this Asset to translate. Supply
	// language_code with this field. Omit both fields to generate original captions.
	SourceCaptionID param.Opt[string] `json:"source_caption_id,omitzero"`
	// LanguageCode specifies the target language for a translated caption. Supply
	// source_caption_id with this field. Omit both fields to transcribe the Asset
	// audio with automatic language detection.
	//
	// Any of "en", "fr", "es", "de", "it", "pt", "nl", "ja", "ko", "zh", "ar", "hi",
	// "ru", "tr", "pl", "sv".
	LanguageCode AssetCaptionOutputParamsLanguageCode `json:"language_code,omitzero"`
	paramObj
}

func (r AssetCaptionOutputParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetCaptionOutputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetCaptionOutputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// LanguageCode specifies the target language for a translated caption. Supply
// source_caption_id with this field. Omit both fields to transcribe the Asset
// audio with automatic language detection.
type AssetCaptionOutputParamsLanguageCode string

const (
	AssetCaptionOutputParamsLanguageCodeEn AssetCaptionOutputParamsLanguageCode = "en"
	AssetCaptionOutputParamsLanguageCodeFr AssetCaptionOutputParamsLanguageCode = "fr"
	AssetCaptionOutputParamsLanguageCodeEs AssetCaptionOutputParamsLanguageCode = "es"
	AssetCaptionOutputParamsLanguageCodeDe AssetCaptionOutputParamsLanguageCode = "de"
	AssetCaptionOutputParamsLanguageCodeIt AssetCaptionOutputParamsLanguageCode = "it"
	AssetCaptionOutputParamsLanguageCodePt AssetCaptionOutputParamsLanguageCode = "pt"
	AssetCaptionOutputParamsLanguageCodeNl AssetCaptionOutputParamsLanguageCode = "nl"
	AssetCaptionOutputParamsLanguageCodeJa AssetCaptionOutputParamsLanguageCode = "ja"
	AssetCaptionOutputParamsLanguageCodeKo AssetCaptionOutputParamsLanguageCode = "ko"
	AssetCaptionOutputParamsLanguageCodeZh AssetCaptionOutputParamsLanguageCode = "zh"
	AssetCaptionOutputParamsLanguageCodeAr AssetCaptionOutputParamsLanguageCode = "ar"
	AssetCaptionOutputParamsLanguageCodeHi AssetCaptionOutputParamsLanguageCode = "hi"
	AssetCaptionOutputParamsLanguageCodeRu AssetCaptionOutputParamsLanguageCode = "ru"
	AssetCaptionOutputParamsLanguageCodeTr AssetCaptionOutputParamsLanguageCode = "tr"
	AssetCaptionOutputParamsLanguageCodePl AssetCaptionOutputParamsLanguageCode = "pl"
	AssetCaptionOutputParamsLanguageCodeSv AssetCaptionOutputParamsLanguageCode = "sv"
)

type AssetCreateStorageParams struct {
	// ID of output Storage in this Project. Omit to use the Project default. Applies
	// to all outputs, including static renditions added later.
	ID param.Opt[string] `json:"id,omitzero"`
	paramObj
}

func (r AssetCreateStorageParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetCreateStorageParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetCreateStorageParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetDefaults struct {
	// Delete generated and partial files from the output Storage when a new Asset
	// fails. The Asset record and original Source are preserved. Cleanup is attempted
	// once after a delay and requires delete permission on the Storage. Defaults to
	// false. Existing Assets are unchanged.
	DeleteFilesOnFailure bool `json:"delete_files_on_failure"`
	// Maximum streaming resolution. Defaults to 1080p on Hobby and 2160p on other
	// plans. 2160p requires Starter or above. Smaller sources are not upscaled. Does
	// not affect static renditions.
	//
	// Any of "1080p", "2160p".
	MaxResolution AssetDefaultsMaxResolution `json:"max_resolution"`
	// Minimum streaming resolution. Defaults to auto, with no minimum. Must not exceed
	// max_resolution. Smaller sources are not upscaled. Does not affect static
	// renditions.
	//
	// Any of "auto", "240p", "360p", "540p", "720p", "1080p", "1440p", "2160p".
	MinResolution AssetDefaultsMinResolution `json:"min_resolution"`
	// PathTemplate specifies the Asset output folder relative to Storage base_prefix.
	// Supports {assetID} and case-sensitive {metadata.<key>}; referenced values must
	// be non-empty. Ignored for Chunkify storage, which always uses {assetID}.
	// Defaults to {assetID}. Maximum template size: 1024 UTF-8 bytes. Expanded prefix:
	// 768 bytes including base_prefix and trailing slash.
	PathTemplate string `json:"path_template"`
	// Allow public playback of new Assets without an API token, through the public
	// preview page and embeds. Defaults to true. Existing Assets are unchanged.
	PublicPlayback bool `json:"public_playback"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeleteFilesOnFailure respjson.Field
		MaxResolution        respjson.Field
		MinResolution        respjson.Field
		PathTemplate         respjson.Field
		PublicPlayback       respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetDefaults) RawJSON() string { return r.JSON.raw }
func (r *AssetDefaults) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetDefaultsMaxResolution string

const (
	AssetDefaultsMaxResolution1080p AssetDefaultsMaxResolution = "1080p"
	AssetDefaultsMaxResolution2160p AssetDefaultsMaxResolution = "2160p"
)

type AssetDefaultsMinResolution string

const (
	AssetDefaultsMinResolutionAuto  AssetDefaultsMinResolution = "auto"
	AssetDefaultsMinResolution240p  AssetDefaultsMinResolution = "240p"
	AssetDefaultsMinResolution360p  AssetDefaultsMinResolution = "360p"
	AssetDefaultsMinResolution540p  AssetDefaultsMinResolution = "540p"
	AssetDefaultsMinResolution720p  AssetDefaultsMinResolution = "720p"
	AssetDefaultsMinResolution1080p AssetDefaultsMinResolution = "1080p"
	AssetDefaultsMinResolution1440p AssetDefaultsMinResolution = "1440p"
	AssetDefaultsMinResolution2160p AssetDefaultsMinResolution = "2160p"
)

type AssetDefaultsParams struct {
	// Delete generated and partial files from the output Storage when a new Asset
	// fails. The Asset record and original Source are preserved. Cleanup is attempted
	// once after a delay and requires delete permission on the Storage. Defaults to
	// false. Existing Assets are unchanged.
	DeleteFilesOnFailure param.Opt[bool] `json:"delete_files_on_failure,omitzero"`
	// PathTemplate specifies the Asset output folder relative to Storage base_prefix.
	// Supports {assetID} and case-sensitive {metadata.<key>}; referenced values must
	// be non-empty. Ignored for Chunkify storage, which always uses {assetID}.
	// Defaults to {assetID}. Maximum template size: 1024 UTF-8 bytes. Expanded prefix:
	// 768 bytes including base_prefix and trailing slash.
	PathTemplate param.Opt[string] `json:"path_template,omitzero"`
	// Allow public playback of new Assets without an API token, through the public
	// preview page and embeds. Defaults to true. Existing Assets are unchanged.
	PublicPlayback param.Opt[bool] `json:"public_playback,omitzero"`
	// Maximum streaming resolution. Defaults to 1080p on Hobby and 2160p on other
	// plans. 2160p requires Starter or above. Smaller sources are not upscaled. Does
	// not affect static renditions.
	//
	// Any of "1080p", "2160p".
	MaxResolution AssetDefaultsMaxResolution `json:"max_resolution,omitzero"`
	// Minimum streaming resolution. Defaults to auto, with no minimum. Must not exceed
	// max_resolution. Smaller sources are not upscaled. Does not affect static
	// renditions.
	//
	// Any of "auto", "240p", "360p", "540p", "720p", "1080p", "1440p", "2160p".
	MinResolution AssetDefaultsMinResolution `json:"min_resolution,omitzero"`
	paramObj
}

func (r AssetDefaultsParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetDefaultsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetDefaultsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetError struct {
	// Machine-readable processing error code.
	Code string `json:"code" api:"required"`
	// Description of the processing failure.
	Message string `json:"message" api:"required"`
	// Processing stage that failed.
	//
	// Any of "ingest", "analysis", "encoding", "packaging", "upload", "validation",
	// "cleanup".
	Stage AssetErrorStage `json:"stage" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Stage       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetError) RawJSON() string { return r.JSON.raw }
func (r *AssetError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Processing stage that failed.
type AssetErrorStage string

const (
	AssetErrorStageIngest     AssetErrorStage = "ingest"
	AssetErrorStageAnalysis   AssetErrorStage = "analysis"
	AssetErrorStageEncoding   AssetErrorStage = "encoding"
	AssetErrorStagePackaging  AssetErrorStage = "packaging"
	AssetErrorStageUpload     AssetErrorStage = "upload"
	AssetErrorStageValidation AssetErrorStage = "validation"
	AssetErrorStageCleanup    AssetErrorStage = "cleanup"
)

// Status specifies the output processing state. Expired means temporary output
// files are no longer available.
type AssetOutputStatus string

const (
	AssetOutputStatusPreparing AssetOutputStatus = "preparing"
	AssetOutputStatusReady     AssetOutputStatus = "ready"
	AssetOutputStatusFailed    AssetOutputStatus = "failed"
	AssetOutputStatusExpired   AssetOutputStatus = "expired"
)

type AssetPoster struct {
	// Image height in pixels.
	Height int64 `json:"height" api:"required"`
	// Image path in Storage.
	Path string `json:"path" api:"required"`
	// Image width in pixels.
	Width int64 `json:"width" api:"required"`
	// Unsigned image CDN URL. Available once the poster exists and Storage has a CDN
	// URL.
	CdnURL string `json:"cdn_url" format:"uri"`
	// Public poster preview URL. Available when the Asset is ready and public_playback
	// is true.
	PreviewURL string `json:"preview_url" format:"uri"`
	// Image size in bytes.
	Size int64 `json:"size"`
	// Position of the selected frame in seconds.
	TimeSeconds float64 `json:"time_seconds"`
	// Signed image URL, valid for up to ten minutes. Available once the poster exists,
	// regardless of public_playback.
	URL string `json:"url" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Height      respjson.Field
		Path        respjson.Field
		Width       respjson.Field
		CdnURL      respjson.Field
		PreviewURL  respjson.Field
		Size        respjson.Field
		TimeSeconds respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetPoster) RawJSON() string { return r.JSON.raw }
func (r *AssetPoster) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current rendition preparation progress. Encoding progress measures processed
// video duration, not elapsed time or playback availability.
type AssetRenditionProgress struct {
	// Stage specifies the current preparation activity. Finalization and streaming
	// publication can overlap encoding; finalizing is shown once encoding has
	// completed.
	//
	// Any of "queued", "starting", "encoding", "finalizing", "uploading".
	Stage AssetRenditionProgressStage `json:"stage" api:"required"`
	// Percent specifies the percentage of the video encoded so far. Present only
	// during encoding when video duration is known. It may decrease if processing
	// restarts. It does not estimate total preparation time.
	Percent float64 `json:"percent"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Stage       respjson.Field
		Percent     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetRenditionProgress) RawJSON() string { return r.JSON.raw }
func (r *AssetRenditionProgress) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Stage specifies the current preparation activity. Finalization and streaming
// publication can overlap encoding; finalizing is shown once encoding has
// completed.
type AssetRenditionProgressStage string

const (
	AssetRenditionProgressStageQueued     AssetRenditionProgressStage = "queued"
	AssetRenditionProgressStageStarting   AssetRenditionProgressStage = "starting"
	AssetRenditionProgressStageEncoding   AssetRenditionProgressStage = "encoding"
	AssetRenditionProgressStageFinalizing AssetRenditionProgressStage = "finalizing"
	AssetRenditionProgressStageUploading  AssetRenditionProgressStage = "uploading"
)

// Original media metadata saved at Asset creation and preserved after Source
// deletion.
type AssetSourceMetadata struct {
	// Original audio bitrate in bits per second, or zero when unavailable.
	AudioBitrate int64 `json:"audio_bitrate" api:"required"`
	// Original audio codec, or an empty string when there is no audio.
	AudioCodec string `json:"audio_codec" api:"required"`
	// Original audio sample rate in Hz, or zero when unavailable.
	AudioSamplerate int64 `json:"audio_samplerate" api:"required"`
	// Original duration in seconds.
	Duration float64 `json:"duration" api:"required"`
	// Original video height in pixels.
	Height int64 `json:"height" api:"required"`
	// Original file size in bytes.
	Size int64 `json:"size" api:"required"`
	// Original video bitrate in bits per second, or zero when unknown.
	VideoBitrate int64 `json:"video_bitrate" api:"required"`
	// Original video codec.
	VideoCodec string `json:"video_codec" api:"required"`
	// Original video frame rate in frames per second.
	VideoFramerate float64 `json:"video_framerate" api:"required"`
	// Original video width in pixels.
	Width int64 `json:"width" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AudioBitrate    respjson.Field
		AudioCodec      respjson.Field
		AudioSamplerate respjson.Field
		Duration        respjson.Field
		Height          respjson.Field
		Size            respjson.Field
		VideoBitrate    respjson.Field
		VideoCodec      respjson.Field
		VideoFramerate  respjson.Field
		Width           respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetSourceMetadata) RawJSON() string { return r.JSON.raw }
func (r *AssetSourceMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetStaticRendition struct {
	// Unique Asset output ID, prefixed with aop\_.
	ID string `json:"id" api:"required"`
	// Parent Asset ID.
	AssetID string `json:"asset_id" api:"required"`
	// Media container.
	Container constant.MP4 `json:"container" default:"mp4"`
	// When the rendition was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Output height in pixels.
	Height int64 `json:"height" api:"required"`
	// MP4 path in Storage. Recreating the same resolution reuses this path and
	// overwrites any retained file.
	Path string `json:"path" api:"required"`
	// Requested resolution selector.
	//
	// Any of "highest", "240p", "360p", "480p", "540p", "720p", "1080p", "1440p",
	// "2160p".
	RequestedResolution AssetStaticRenditionRequestedResolution `json:"requested_resolution" api:"required"`
	// Selected output resolution. May be smaller than 240p for small sources. Use
	// width and height for pixel dimensions.
	Resolution string `json:"resolution" api:"required"`
	// Processing status of this MP4, independent of streaming outputs.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetStaticRenditionStatus `json:"status" api:"required"`
	// Storage containing this rendition, inherited from its Asset.
	StorageID string `json:"storage_id" api:"required"`
	// When the rendition was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Video codec.
	VideoCodec constant.H264 `json:"video_codec" default:"h264"`
	// Output width in pixels.
	Width int64 `json:"width" api:"required"`
	// Measured audio bitrate in bits per second. Omitted until known or when there is
	// no audio.
	AudioBitrate int64 `json:"audio_bitrate"`
	// Measured audio codec. Omitted until known or when there is no audio.
	AudioCodec string `json:"audio_codec"`
	// Measured audio sample rate in Hz. Omitted until known or when there is no audio.
	AudioSamplerate int64 `json:"audio_samplerate"`
	// Unsigned MP4 CDN URL. Available when ready and unexpired and Storage has a CDN
	// URL.
	CdnURL string `json:"cdn_url" format:"uri"`
	// Output duration in seconds. Omitted until ready.
	Duration float64 `json:"duration"`
	// A customer-facing Asset output processing failure.
	Error shared.AssetOutputError `json:"error"`
	// Progress specifies the current processing stage and encoding percentage. Omitted
	// after processing ends.
	Progress AssetRenditionProgress `json:"progress"`
	// When the MP4 became available.
	ReadyAt time.Time `json:"ready_at" format:"date-time"`
	// File size in bytes. Omitted until ready.
	Size int64 `json:"size"`
	// Signed MP4 download URL, available when ready and unexpired. Valid for up to ten
	// minutes. Retrieve the output to refresh it. Independent of public_playback.
	URL string `json:"url" format:"uri"`
	// Measured video bitrate in bits per second. Omitted until ready.
	VideoBitrate int64 `json:"video_bitrate"`
	// Measured video frame rate in frames per second. Omitted until known.
	VideoFramerate float64 `json:"video_framerate"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AssetID             respjson.Field
		Container           respjson.Field
		CreatedAt           respjson.Field
		Height              respjson.Field
		Path                respjson.Field
		RequestedResolution respjson.Field
		Resolution          respjson.Field
		Status              respjson.Field
		StorageID           respjson.Field
		UpdatedAt           respjson.Field
		VideoCodec          respjson.Field
		Width               respjson.Field
		AudioBitrate        respjson.Field
		AudioCodec          respjson.Field
		AudioSamplerate     respjson.Field
		CdnURL              respjson.Field
		Duration            respjson.Field
		Error               respjson.Field
		Progress            respjson.Field
		ReadyAt             respjson.Field
		Size                respjson.Field
		URL                 respjson.Field
		VideoBitrate        respjson.Field
		VideoFramerate      respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetStaticRendition) RawJSON() string { return r.JSON.raw }
func (r *AssetStaticRendition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Requested resolution selector.
type AssetStaticRenditionRequestedResolution string

const (
	AssetStaticRenditionRequestedResolutionHighest AssetStaticRenditionRequestedResolution = "highest"
	AssetStaticRenditionRequestedResolution240p    AssetStaticRenditionRequestedResolution = "240p"
	AssetStaticRenditionRequestedResolution360p    AssetStaticRenditionRequestedResolution = "360p"
	AssetStaticRenditionRequestedResolution480p    AssetStaticRenditionRequestedResolution = "480p"
	AssetStaticRenditionRequestedResolution540p    AssetStaticRenditionRequestedResolution = "540p"
	AssetStaticRenditionRequestedResolution720p    AssetStaticRenditionRequestedResolution = "720p"
	AssetStaticRenditionRequestedResolution1080p   AssetStaticRenditionRequestedResolution = "1080p"
	AssetStaticRenditionRequestedResolution1440p   AssetStaticRenditionRequestedResolution = "1440p"
	AssetStaticRenditionRequestedResolution2160p   AssetStaticRenditionRequestedResolution = "2160p"
)

// Processing status of this MP4, independent of streaming outputs.
type AssetStaticRenditionStatus string

const (
	AssetStaticRenditionStatusPreparing AssetStaticRenditionStatus = "preparing"
	AssetStaticRenditionStatusReady     AssetStaticRenditionStatus = "ready"
	AssetStaticRenditionStatusFailed    AssetStaticRenditionStatus = "failed"
	AssetStaticRenditionStatusExpired   AssetStaticRenditionStatus = "expired"
)

// Parameters for an independently processed H.264 MP4 rendition.
//
// The property Resolution is required.
type AssetStaticRenditionCreateParams struct {
	// H.264 MP4 resolution. highest selects the largest supported output without
	// upscaling. Hobby supports up to 1080p; other plans support up to 2160p.
	// Independent of the streaming resolution limits.
	//
	// Any of "highest", "240p", "360p", "480p", "540p", "720p", "1080p", "1440p",
	// "2160p".
	Resolution AssetStaticRenditionCreateParamsResolution `json:"resolution,omitzero" api:"required"`
	paramObj
}

func (r AssetStaticRenditionCreateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetStaticRenditionCreateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetStaticRenditionCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// H.264 MP4 resolution. highest selects the largest supported output without
// upscaling. Hobby supports up to 1080p; other plans support up to 2160p.
// Independent of the streaming resolution limits.
type AssetStaticRenditionCreateParamsResolution string

const (
	AssetStaticRenditionCreateParamsResolutionHighest AssetStaticRenditionCreateParamsResolution = "highest"
	AssetStaticRenditionCreateParamsResolution240p    AssetStaticRenditionCreateParamsResolution = "240p"
	AssetStaticRenditionCreateParamsResolution360p    AssetStaticRenditionCreateParamsResolution = "360p"
	AssetStaticRenditionCreateParamsResolution480p    AssetStaticRenditionCreateParamsResolution = "480p"
	AssetStaticRenditionCreateParamsResolution540p    AssetStaticRenditionCreateParamsResolution = "540p"
	AssetStaticRenditionCreateParamsResolution720p    AssetStaticRenditionCreateParamsResolution = "720p"
	AssetStaticRenditionCreateParamsResolution1080p   AssetStaticRenditionCreateParamsResolution = "1080p"
	AssetStaticRenditionCreateParamsResolution1440p   AssetStaticRenditionCreateParamsResolution = "1440p"
	AssetStaticRenditionCreateParamsResolution2160p   AssetStaticRenditionCreateParamsResolution = "2160p"
)

// An Asset-owned static rendition output and its canonical resource details.
type AssetStaticRenditionOutput struct {
	// Id identifies the Asset output, prefixed with aop\_. The type field identifies
	// the output kind.
	ID string `json:"id" api:"required"`
	// AssetId identifies the owning Asset.
	AssetID string `json:"asset_id" api:"required"`
	// Details contains the canonical typed output resource, including its available
	// delivery fields.
	Details AssetStaticRendition `json:"details" api:"required"`
	// Status specifies the output processing state. Expired means temporary output
	// files are no longer available.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetOutputStatus `json:"status" api:"required"`
	// Type identifies the output kind.
	Type constant.StaticRendition `json:"type" default:"static_rendition"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AssetID     respjson.Field
		Details     respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetStaticRenditionOutput) RawJSON() string { return r.JSON.raw }
func (r *AssetStaticRenditionOutput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create an Asset-owned static rendition output.
//
// The properties Params, Type are required.
type AssetStaticRenditionOutputCreateParams struct {
	// Params specifies the settings for this output type.
	Params AssetStaticRenditionCreateParams `json:"params,omitzero" api:"required"`
	// Type specifies the output kind to create.
	//
	// This field can be elided, and will marshal its zero value as "static_rendition".
	Type constant.StaticRendition `json:"type" default:"static_rendition"`
	paramObj
}

func (r AssetStaticRenditionOutputCreateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetStaticRenditionOutputCreateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetStaticRenditionOutputCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetStatus string

const (
	AssetStatusPreparing AssetStatus = "preparing"
	AssetStatusReady     AssetStatus = "ready"
	AssetStatusFailed    AssetStatus = "failed"
	AssetStatusExpired   AssetStatus = "expired"
)

// Generate additional thumbnails from a ready Asset using its retained input,
// folder and Storage. Specify exactly one of timestamps or count. Each layout,
// format and size combination can be requested once.
type AssetThumbnailCreateParams struct {
	// Count specifies 1 to 100 thumbnails at the middle of equal sections of the
	// selected range.
	Count param.Opt[int64] `json:"count,omitzero"`
	// Size specifies the maximum image or tile edge in pixels, from 64 to 1920.
	// Defaults to 320. Odd sizes are supported. Preserves display aspect ratio without
	// cropping or upscaling.
	Size param.Opt[int64] `json:"size,omitzero"`
	// Format selects JPEG or WebP. Defaults to JPEG.
	//
	// Any of "jpeg", "webp".
	Format ThumbnailFormat `json:"format,omitzero"`
	// Metadata attaches string values to this request. The serialized object may
	// contain at most 2048 bytes.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Output selects images or sprites. Defaults to images.
	//
	// Any of "images", "sprites".
	Output ThumbnailOutput `json:"output,omitzero"`
	// Range limits sampling to part of the Source. Defaults to the whole Source
	// duration.
	Range ThumbnailRangeParams `json:"range,omitzero"`
	// Timestamps specifies 1 to 100 Source-relative target times in seconds. Every
	// timestamp must be within the selected range, including its start and excluding
	// its end. Repeated targets produce separate outputs.
	Timestamps []float64 `json:"timestamps,omitzero"`
	paramObj
}

func (r AssetThumbnailCreateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetThumbnailCreateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetThumbnailCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An Asset-owned thumbnail output and its canonical resource details.
type AssetThumbnailOutput struct {
	// Id identifies the Asset output, prefixed with aop\_. The type field identifies
	// the output kind.
	ID string `json:"id" api:"required"`
	// AssetId identifies the owning Asset.
	AssetID string `json:"asset_id" api:"required"`
	// Details contains the canonical typed output resource, including its available
	// delivery fields.
	Details Thumbnail `json:"details" api:"required"`
	// Status specifies the output processing state. Expired means temporary output
	// files are no longer available.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetOutputStatus `json:"status" api:"required"`
	// Type identifies the output kind.
	Type constant.Thumbnail `json:"type" default:"thumbnail"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AssetID     respjson.Field
		Details     respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetThumbnailOutput) RawJSON() string { return r.JSON.raw }
func (r *AssetThumbnailOutput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create an Asset-owned thumbnail output.
//
// The properties Params, Type are required.
type AssetThumbnailOutputCreateParams struct {
	// Params specifies the settings for this output type.
	Params AssetThumbnailCreateParams `json:"params" api:"required"`
	// Type specifies the output kind to create.
	//
	// This field can be elided, and will marshal its zero value as "thumbnail".
	Type constant.Thumbnail `json:"type" default:"thumbnail"`
	paramObj
}

func (r AssetThumbnailOutputCreateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetThumbnailOutputCreateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetThumbnailOutputCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetTimelinePreviews struct {
	// Thumbnail image layout.
	Format constant.Sprite `json:"format" default:"sprite"`
	// WebVTT file path in Storage.
	VttPath string `json:"vtt_path" api:"required"`
	// Unsigned WebVTT CDN URL. Available when the Asset is ready and Storage has a CDN
	// URL.
	CdnURL string `json:"cdn_url" format:"uri"`
	// Number of thumbnails.
	ImageCount int64 `json:"image_count"`
	// Target thumbnail sampling interval in seconds. The WebVTT file provides actual
	// cue timestamps.
	IntervalSeconds float64 `json:"interval_seconds"`
	// Public WebVTT preview URL with signed image references. Available when the Asset
	// is ready and public_playback is true.
	PreviewURL string `json:"preview_url" format:"uri"`
	// Combined WebVTT and sprite image size in bytes.
	Size int64 `json:"size"`
	// Number of sprite images containing the thumbnails.
	SpriteCount int64 `json:"sprite_count"`
	// Thumbnail height in pixels.
	ThumbnailHeight int64 `json:"thumbnail_height"`
	// Thumbnail width in pixels.
	ThumbnailWidth int64 `json:"thumbnail_width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Format          respjson.Field
		VttPath         respjson.Field
		CdnURL          respjson.Field
		ImageCount      respjson.Field
		IntervalSeconds respjson.Field
		PreviewURL      respjson.Field
		Size            respjson.Field
		SpriteCount     respjson.Field
		ThumbnailHeight respjson.Field
		ThumbnailWidth  respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetTimelinePreviews) RawJSON() string { return r.JSON.raw }
func (r *AssetTimelinePreviews) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An original-language transcript. Content is included in ready output responses
// and lifecycle event snapshots. Transcripts have no download or CDN URL.
type AssetTranscript struct {
	// Id identifies the Asset output, prefixed with aop\_.
	ID string `json:"id" api:"required"`
	// Status specifies the output processing state. Expired means temporary output
	// files are no longer available.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetOutputStatus `json:"status" api:"required"`
	// Content contains the complete text and timed segments. Included when ready;
	// omitted while preparing, failed or expired.
	Content AssetTranscriptContent `json:"content"`
	// A customer-facing Asset output processing failure.
	Error shared.AssetOutputError `json:"error"`
	// LanguageCode identifies the detected primary language, such as en. Omitted
	// before recognition or when no speech is detected.
	LanguageCode string `json:"language_code"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Status       respjson.Field
		Content      respjson.Field
		Error        respjson.Field
		LanguageCode respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetTranscript) RawJSON() string { return r.JSON.raw }
func (r *AssetTranscript) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The complete transcript and its timed passages. An audio track without speech
// produces empty text and an empty segments array.
type AssetTranscriptContent struct {
	// Segments contains timed passages in chronological order. Individual word
	// timestamps are not included.
	Segments []AssetTranscriptSegment `json:"segments" api:"required"`
	// Text contains the complete recognized speech in the original language.
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Segments    respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetTranscriptContent) RawJSON() string { return r.JSON.raw }
func (r *AssetTranscriptContent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An Asset-owned transcript output and its content.
type AssetTranscriptOutput struct {
	// Id identifies the Asset output, prefixed with aop\_.
	ID string `json:"id" api:"required"`
	// AssetId identifies the owning Asset.
	AssetID string `json:"asset_id" api:"required"`
	// An original-language transcript. Content is included in ready output responses
	// and lifecycle event snapshots. Transcripts have no download or CDN URL.
	Details AssetTranscript `json:"details" api:"required"`
	// Status specifies the output processing state. Expired means temporary output
	// files are no longer available.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetOutputStatus `json:"status" api:"required"`
	// Type identifies the output kind.
	Type constant.Transcript `json:"type" default:"transcript"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		AssetID     respjson.Field
		Details     respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetTranscriptOutput) RawJSON() string { return r.JSON.raw }
func (r *AssetTranscriptOutput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create or reuse the original-language transcript for an Asset. Caption
// generation shares this transcript and its speech-recognition charge.
//
// The properties Params, Type are required.
type AssetTranscriptOutputCreateParams struct {
	// Parameters for an original-language transcript. Pass an empty object; the spoken
	// language is detected automatically.
	Params AssetTranscriptOutputParams `json:"params" api:"required"`
	// Type specifies the output kind.
	//
	// This field can be elided, and will marshal its zero value as "transcript".
	Type constant.Transcript `json:"type" default:"transcript"`
	paramObj
}

func (r AssetTranscriptOutputCreateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetTranscriptOutputCreateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetTranscriptOutputCreateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Parameters for an original-language transcript. Pass an empty object; the spoken
// language is detected automatically.
type AssetTranscriptOutputParams struct {
	paramObj
}

func (r AssetTranscriptOutputParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetTranscriptOutputParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetTranscriptOutputParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A timed passage of recognized speech. Times are seconds from the start of the
// Asset.
type AssetTranscriptSegment struct {
	// End specifies the passage end time in seconds.
	End float64 `json:"end" api:"required"`
	// Start specifies the passage start time in seconds.
	Start float64 `json:"start" api:"required"`
	// Text contains the recognized passage, including punctuation.
	Text string `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AssetTranscriptSegment) RawJSON() string { return r.JSON.raw }
func (r *AssetTranscriptSegment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetNewParams struct {
	// ID of the video Source to process.
	SourceID string `json:"source_id" api:"required"`
	// WorkflowId specifies the Workflow to select. Omit to use the Project default.
	// Set null to disable automatic actions. The current revision is pinned when
	// creation is accepted.
	WorkflowID param.Opt[string] `json:"workflow_id,omitzero"`
	// PathTemplate specifies the Asset output folder relative to Storage base_prefix.
	// Supports {assetID} and case-sensitive {metadata.<key>}; referenced values must
	// be non-empty. Ignored for Chunkify storage, which always uses {assetID}.
	// Overrides the Project default. Defaults to {assetID} when neither is set.
	// Maximum template size: 1024 UTF-8 bytes. Expanded prefix: 768 bytes including
	// base_prefix and trailing slash.
	PathTemplate param.Opt[string] `json:"path_template,omitzero"`
	// Allow public playback without an API token, through the public preview page and
	// embeds. Omit to use the Project default. Does not control CDN or static download
	// access.
	PublicPlayback param.Opt[bool] `json:"public_playback,omitzero"`
	// Asset title, up to 256 characters. Defaults to an empty string.
	Title param.Opt[string] `json:"title,omitzero"`
	// Maximum streaming resolution. Omit to use the Project default, or the plan
	// maximum if unset. 2160p requires Starter or above. Smaller sources are not
	// upscaled. Does not affect static renditions.
	//
	// Any of "1080p", "2160p".
	MaxResolution AssetNewParamsMaxResolution `json:"max_resolution,omitzero"`
	// String metadata with a maximum encoded JSON size of 2048 bytes.
	Metadata map[string]string `json:"metadata,omitzero"`
	// Minimum streaming resolution. Omit to use the Project default; auto removes the
	// minimum. Must not exceed max_resolution. Smaller sources are not upscaled. Does
	// not affect static renditions.
	//
	// Any of "auto", "240p", "360p", "540p", "720p", "1080p", "1440p", "2160p".
	MinResolution AssetNewParamsMinResolution `json:"min_resolution,omitzero"`
	// Output Storage. Omit to use the Project default. The path_template controls the
	// folder for generated output paths.
	Storage AssetCreateStorageParams `json:"storage,omitzero"`
	paramObj
}

func (r AssetNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Maximum streaming resolution. Omit to use the Project default, or the plan
// maximum if unset. 2160p requires Starter or above. Smaller sources are not
// upscaled. Does not affect static renditions.
type AssetNewParamsMaxResolution string

const (
	AssetNewParamsMaxResolution1080p AssetNewParamsMaxResolution = "1080p"
	AssetNewParamsMaxResolution2160p AssetNewParamsMaxResolution = "2160p"
)

// Minimum streaming resolution. Omit to use the Project default; auto removes the
// minimum. Must not exceed max_resolution. Smaller sources are not upscaled. Does
// not affect static renditions.
type AssetNewParamsMinResolution string

const (
	AssetNewParamsMinResolutionAuto  AssetNewParamsMinResolution = "auto"
	AssetNewParamsMinResolution240p  AssetNewParamsMinResolution = "240p"
	AssetNewParamsMinResolution360p  AssetNewParamsMinResolution = "360p"
	AssetNewParamsMinResolution540p  AssetNewParamsMinResolution = "540p"
	AssetNewParamsMinResolution720p  AssetNewParamsMinResolution = "720p"
	AssetNewParamsMinResolution1080p AssetNewParamsMinResolution = "1080p"
	AssetNewParamsMinResolution1440p AssetNewParamsMinResolution = "1440p"
	AssetNewParamsMinResolution2160p AssetNewParamsMinResolution = "2160p"
)

type AssetNewResponseEnvelope struct {
	Data   Asset            `json:"data" api:"required"`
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
func (r AssetNewResponseEnvelope) RawJSON() string { return r.JSON.raw }
func (r *AssetNewResponseEnvelope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetGetResponseEnvelope struct {
	Data   Asset            `json:"data" api:"required"`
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
func (r AssetGetResponseEnvelope) RawJSON() string { return r.JSON.raw }
func (r *AssetGetResponseEnvelope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetUpdateParams struct {
	// Allow public playback without an API token, through the public preview page and
	// embeds. Does not control CDN or static download access. Disabling it does not
	// revoke signed URLs already issued.
	PublicPlayback param.Opt[bool] `json:"public_playback,omitzero"`
	// Asset title, up to 256 characters. Send an empty string to clear it; omit to
	// leave unchanged.
	Title param.Opt[string] `json:"title,omitzero"`
	// Replaces all metadata. Send {} to clear it; omit to leave unchanged. Maximum
	// encoded JSON size: 2,048 bytes.
	Metadata map[string]string `json:"metadata,omitzero"`
	paramObj
}

func (r AssetUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AssetUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AssetUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AssetListParams struct {
	// Maximum number of Assets to return.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Number of Assets to skip.
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// Case-insensitive search of Asset IDs and titles.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Filter Assets linked to this Source. Omit to include Assets from all Sources in
	// the Project.
	SourceID param.Opt[string] `query:"source_id,omitzero" json:"-"`
	// Filter by output Storage ID.
	StorageID param.Opt[string] `query:"storage_id,omitzero" json:"-"`
	// Filter Assets created through this upload link.
	UploadLinkID param.Opt[string]      `query:"upload_link_id,omitzero" json:"-"`
	Created      AssetListParamsCreated `query:"created,omitzero" json:"-"`
	// Filter by metadata. Repeat key:value pairs to match all supplied metadata
	// conditions.
	Metadata []string `query:"metadata,omitzero" json:"-"`
	// Filter by Asset status.
	//
	// Any of "preparing", "ready", "failed", "expired".
	Status AssetStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AssetListParams]'s query parameters as `url.Values`.
func (r AssetListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AssetListParamsCreated struct {
	// Created at or after this Unix timestamp in seconds.
	Gte param.Opt[int64] `query:"gte,omitzero" json:"-"`
	// Created at or before this Unix timestamp in seconds.
	Lte param.Opt[int64] `query:"lte,omitzero" json:"-"`
	// Creation-time ordering. Defaults to newest first.
	//
	// Any of "asc", "desc".
	Sort string `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AssetListParamsCreated]'s query parameters as `url.Values`.
func (r AssetListParamsCreated) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AssetDeleteParams struct {
	// Also delete all files under the Asset's storage prefix, including streaming and
	// static outputs. Other files and the original input are preserved. Defaults to
	// false, which preserves published media files. Private transcript text and saved
	// subtitle copies are always scheduled for removal. File deletion is irreversible.
	// If cleanup fails, records remain for retry, but files may already be deleted.
	DeleteFiles param.Opt[bool] `query:"delete_files,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AssetDeleteParams]'s query parameters as `url.Values`.
func (r AssetDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
