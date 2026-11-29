package app

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestRunningHubSaleMatchesActualResolution(t *testing.T) {
	channel := model.ChannelModel{Protocol: model.ChannelInterfaceRunningHubVideo, PriceTiers: []model.ChannelModelPriceTier{
		{ID: "480", Resolution: "480p", PriceConfigured: true, Enabled: true},
		{ID: "720", Resolution: "720p", PriceConfigured: true, Enabled: true},
		{ID: "default", PriceConfigured: true, Enabled: true},
	}}
	intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"vquality": "720p"}}
	s := &Service{}
	for _, id := range []string{"480", "default"} {
		if tier, err := s.channelModelPriceTierForBilling(channel, id, "video", intent); err == nil || tier != nil {
			t.Fatalf("accepted price tier %q for a 720p job", id)
		}
	}
	for _, id := range []string{"", "720"} {
		if tier, err := s.channelModelPriceTierForBilling(channel, id, "video", intent); err != nil || tier == nil || tier.ID != "720" {
			t.Fatalf("expected 720p price tier, got %#v, %v", tier, err)
		}
	}
}

func TestRunningHubSaleKeepsLegacyMegapixelTiersSelectable(t *testing.T) {
	channel := model.ChannelModel{Protocol: model.ChannelInterfaceRunningHubVideo, PriceTiers: []model.ChannelModelPriceTier{
		{ID: "legacy-480", Resolution: "0.5", PriceConfigured: true, Enabled: true},
		{ID: "legacy-720", Resolution: "0.9", PriceConfigured: true, Enabled: true},
		{ID: "legacy-1080", Resolution: "2.0", PriceConfigured: true, Enabled: true},
		{ID: "legacy-1500", Resolution: "1.5", PriceConfigured: true, Enabled: true},
	}}
	s := &Service{}
	for _, test := range []struct {
		resolution string
		want       string
	}{
		{"480p", "legacy-480"}, {"720p", "legacy-720"}, {"1080p", "legacy-1080"},
	} {
		intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"vquality": test.resolution}}
		tier, err := s.channelModelPriceTierForBilling(channel, "", "video", intent)
		if err != nil || tier == nil || tier.ID != test.want {
			t.Fatalf("resolution %s matched %#v, %v; want %s", test.resolution, tier, err, test.want)
		}
	}
	intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"vquality": "1080p"}}
	if tier, err := s.channelModelPriceTierForBilling(channel, "legacy-1500", "video", intent); err == nil || tier != nil {
		t.Fatalf("removed 1.5 MP tier was accepted: %#v, %v", tier, err)
	}
}

func TestRunningHubResolutionCompatibilityIsProtocolSpecific(t *testing.T) {
	protocol := string(model.ChannelInterfaceRunningHubVideo)
	for _, test := range []struct {
		raw  string
		want string
	}{
		{raw: "0.4", want: "480p"},
		{raw: "0.5", want: "480p"},
		{raw: "0.9", want: "720p"},
		{raw: "2.0", want: "1080p"},
		{raw: "1.5", want: "1.5"},
	} {
		if got := normalizeChannelModelTierResolutionForProtocol(test.raw, protocol); got != test.want {
			t.Errorf("RunningHub %q normalized to %q, want %q", test.raw, got, test.want)
		}
	}
	if got := normalizeChannelModelTierResolution("0.5"); got == "480p" {
		t.Fatalf("generic video normalization must not reinterpret RunningHub MP value: %q", got)
	}
	for _, test := range []struct {
		raw  string
		want string
	}{{"0.5", "480p"}, {"0.9", "720p"}, {"2.0", "1080p"}, {"1.5", "1.5"}} {
		selector, _, _, err := normalizeChannelModelTierSelectorForProtocol("video", ChannelModelPriceTierRequest{Selector: map[string]string{"vquality": test.raw}}, protocol)
		if err != nil || selector["vquality"] != test.want {
			t.Errorf("RunningHub selector %q normalized to %#v, %v; want %q", test.raw, selector, err, test.want)
		}
	}
	profile := DefaultModelCapabilityConfigForModel(protocol, "2112923637551575042")
	rawConfig := mustEncodeModelCapabilityConfig(t, profile)
	for _, test := range []struct {
		resolution string
		wantErr    bool
	}{{"0.5", false}, {"0.9", false}, {"2.0", false}, {"1.5", true}} {
		tier := model.ChannelModelPriceTier{Resolution: test.resolution, Selector: map[string]string{"vquality": test.resolution}}
		err := validateChannelModelTierCapabilities([]model.ChannelModelPriceTier{tier}, rawConfig, "video", protocol)
		if (err != nil) != test.wantErr {
			t.Errorf("validation for %q returned %v; wantErr=%t", test.resolution, err, test.wantErr)
		}
	}
}
