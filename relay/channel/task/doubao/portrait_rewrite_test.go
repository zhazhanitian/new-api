package doubao

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRejectPortraitAssets(t *testing.T) {
	content := []ContentItem{
		{Type: "text", Text: "hello"},
		{Type: "image_url", ImageURL: &MediaURL{URL: "asset://volc-a"}},
		{Type: "image_url", ImageURL: &MediaURL{URL: "https://example.com/a.png"}},
	}
	err := rejectPortraitAssets(content)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Seedance 已不支持火山人像素材 ID")
	assert.Contains(t, err.Error(), "asset://volc-a")
	assert.Equal(t, "https://example.com/a.png", content[2].ImageURL.URL)

	public := []ContentItem{{Type: "image_url", ImageURL: &MediaURL{URL: "https://example.com/a.png"}}}
	require.NoError(t, rejectPortraitAssets(public))

	foreign := []ContentItem{{Type: "video_url", VideoURL: &MediaURL{URL: "asset://asset-20260724150000-abc12"}}}
	err = rejectPortraitAssets(foreign)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "asset://asset-20260724150000-abc12")
}
