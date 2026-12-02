// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package chunkify_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/chunkifydev/chunkify-go"
	"github.com/chunkifydev/chunkify-go/internal/testutil"
	"github.com/chunkifydev/chunkify-go/option"
)

func TestProjectNew(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := chunkify.NewClient(
		option.WithBaseURL(baseURL),
		option.WithProjectAccessToken("My Project Access Token"),
		option.WithTeamAccessToken("My Team Access Token"),
	)
	_, err := client.Projects.New(context.TODO(), chunkify.ProjectNewParams{
		Name: "My Project",
	})
	if err != nil {
		var apierr *chunkify.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProjectGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := chunkify.NewClient(
		option.WithBaseURL(baseURL),
		option.WithProjectAccessToken("My Project Access Token"),
		option.WithTeamAccessToken("My Team Access Token"),
	)
	_, err := client.Projects.Get(context.TODO(), "projectId")
	if err != nil {
		var apierr *chunkify.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProjectUpdateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := chunkify.NewClient(
		option.WithBaseURL(baseURL),
		option.WithProjectAccessToken("My Project Access Token"),
		option.WithTeamAccessToken("My Team Access Token"),
	)
	err := client.Projects.Update(
		context.TODO(),
		"projectId",
		chunkify.ProjectUpdateParams{
			AssetDefaults: chunkify.AssetDefaultsParams{
				DeleteFilesOnFailure: chunkify.Bool(true),
				MaxResolution:        chunkify.AssetDefaultsMaxResolution1080p,
				MinResolution:        chunkify.AssetDefaultsMinResolutionAuto,
				PathTemplate:         chunkify.String("videos/{metadata.VideoID}"),
				PublicPlayback:       chunkify.Bool(true),
			},
			DefaultWorkflowID: chunkify.String("x"),
			Name:              chunkify.String("name"),
			PlayerAppearance: chunkify.PlayerAppearanceParams{
				Brand: chunkify.PlayerBrandParams{
					ImageURL: "data:image/png;base64,iVBORw0KGgo...",
					Label:    chunkify.String("Site"),
					LinkURL:  chunkify.String("https://www.site.com"),
				},
				Dark: chunkify.PlayerPaletteParams{
					Accent:    "#16a34a",
					Primary:   "#ffffff",
					Secondary: "#00000000",
				},
				HiddenControls: []chunkify.PlayerControl{chunkify.PlayerControlCaptions},
				Light: chunkify.PlayerPaletteParams{
					Accent:    "#16a34a",
					Primary:   "#ffffff",
					Secondary: "#00000000",
				},
				Mode: chunkify.PlayerThemeModeAuto,
				Watermark: chunkify.PlayerWatermarkParams{
					ImageURL: "data:image/png;base64,iVBORw0KGgo...",
					Autohide: chunkify.Bool(true),
					Offset:   chunkify.Float(0),
					Opacity:  chunkify.Float(0),
					Position: chunkify.PlayerWatermarkPositionTopLeft,
					Size:     chunkify.Float(1),
				},
			},
			StorageID: chunkify.String("xxxx"),
		},
	)
	if err != nil {
		var apierr *chunkify.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProjectList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := chunkify.NewClient(
		option.WithBaseURL(baseURL),
		option.WithProjectAccessToken("My Project Access Token"),
		option.WithTeamAccessToken("My Team Access Token"),
	)
	_, err := client.Projects.List(context.TODO())
	if err != nil {
		var apierr *chunkify.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestProjectDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := chunkify.NewClient(
		option.WithBaseURL(baseURL),
		option.WithProjectAccessToken("My Project Access Token"),
		option.WithTeamAccessToken("My Team Access Token"),
	)
	err := client.Projects.Delete(context.TODO(), "projectId")
	if err != nil {
		var apierr *chunkify.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
