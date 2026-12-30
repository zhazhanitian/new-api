package common

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
)

func TestDoubaoVoiceChannelUsesAudioSpeechEndpoint(t *testing.T) {
	got := GetEndpointTypesByChannelType(constant.ChannelTypeDoubaoVoice, "doubao-seed-tts-3.0")
	if len(got) != 1 || got[0] != constant.EndpointTypeAudioSpeech {
		t.Fatalf("got %v, want [%s]", got, constant.EndpointTypeAudioSpeech)
	}

	info, ok := GetDefaultEndpointInfo(constant.EndpointTypeAudioSpeech)
	if !ok {
		t.Fatal("missing default audio-speech endpoint")
	}
	if info.Path != "/v1/audio/speech" || info.Method != "POST" {
		t.Fatalf("got %+v, want POST /v1/audio/speech", info)
	}
}

func TestTokenHubChannelUses3DGenerationEndpoint(t *testing.T) {
	got := GetEndpointTypesByChannelType(constant.ChannelTypeTokenHub, "hy-3d-3.6")
	if len(got) != 1 || got[0] != constant.EndpointType3DGeneration {
		t.Fatalf("got %v, want [%s]", got, constant.EndpointType3DGeneration)
	}

	info, ok := GetDefaultEndpointInfo(constant.EndpointType3DGeneration)
	if !ok {
		t.Fatal("missing default 3d-generation endpoint")
	}
	if info.Path != "/v1/3d/generations" || info.Method != "POST" {
		t.Fatalf("got %+v, want POST /v1/3d/generations", info)
	}
}
