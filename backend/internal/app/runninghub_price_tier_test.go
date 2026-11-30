package app

import (
	"fmt"
	"testing"

	"yingce/backend/internal/model"
	protocolcontract "yingce/backend/internal/protocol"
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

func TestRunningHubPriceTierExecutionConfigIsNotAMatchCondition(t *testing.T) {
	protocol := string(model.ChannelInterfaceRunningHubVideo)
	selector, _, _, err := normalizeChannelModelTierSelectorForProtocol("video", ChannelModelPriceTierRequest{Selector: map[string]string{"vquality": "1080p", runningHubExecutionTierSelectorKey: "PLUS"}}, protocol)
	if err != nil || selector["vquality"] != "1080p" || selector[runningHubExecutionTierSelectorKey] != "plus" {
		t.Fatalf("normalized selector = %#v, %v", selector, err)
	}
	if matchedSelector := skuSelectorForTier(model.ChannelModelPriceTier{SelectorJSON: `{"vquality":"1080p","executionTier":"plus"}`}); len(matchedSelector) != 1 || matchedSelector["vquality"] != "1080p" {
		t.Fatalf("execution tier leaked into price matching: %#v", matchedSelector)
	}
	if _, _, _, err := normalizeChannelModelTierSelectorForProtocol("video", ChannelModelPriceTierRequest{Selector: map[string]string{runningHubExecutionTierSelectorKey: "plus"}}, string(model.ChannelInterfaceVolcengineArkVideo)); err == nil {
		t.Fatal("accepted RunningHub execution tier on a different protocol")
	}
	if _, _, _, err := normalizeChannelModelTierSelectorForProtocol("image", ChannelModelPriceTierRequest{Selector: map[string]string{runningHubExecutionTierSelectorKey: "plus"}}, string(model.ChannelInterfaceRunningHubImage), []protocolcontract.ImageParameter{{Name: "size", Type: "string", Values: []any{"1:1"}}}); err == nil {
		t.Fatal("accepted RunningHub execution tier on an image selector")
	}

	channel := model.ChannelModel{Protocol: model.ChannelInterfaceRunningHubVideo, PriceTiers: []model.ChannelModelPriceTier{
		{ID: "1080", SelectorJSON: `{"vquality":"1080p","executionTier":"plus"}`, PriceConfigured: true, Enabled: true},
		{ID: "720", SelectorJSON: `{"vquality":"720p","executionTier":"standard"}`, PriceConfigured: true, Enabled: true},
	}}
	for resolution, want := range map[string]string{"1080p": "1080", "720p": "720"} {
		matched := channelModelPriceTierForIntent(channel, ModelRequestIntent{Capability: "video", Options: map[string]any{"vquality": resolution}})
		if matched == nil || matched.ID != want {
			t.Fatalf("resolution %s matched %#v, want %s", resolution, matched, want)
		}
	}
}

func TestRunningHubPriceTiersCannotDuplicatePublicSpecWithDifferentExecutionTier(t *testing.T) {
	profile := DefaultModelCapabilityConfigForModel(string(model.ChannelInterfaceRunningHubVideo), "workflow")
	config, err := NormalizeModelCapabilityConfigForModel("video", string(model.ChannelInterfaceRunningHubVideo), "workflow", profile)
	if err != nil {
		t.Fatal(err)
	}
	makeTier := func(resolution, executionTier string) ChannelModelPriceTierRequest {
		return ChannelModelPriceTierRequest{
			Selector:    map[string]string{"vquality": resolution, runningHubExecutionTierSelectorKey: executionTier},
			BillingMode: "fixed_request", UnitPriceMicrocredits: 1_000_000, PriceConfigured: true,
		}
	}
	id := 0
	nextID := func(prefix string) (string, error) {
		id++
		return fmt.Sprintf("%s-%d", prefix, id), nil
	}

	_, err = normalizeChannelModelPriceTiersWithIDs(ChannelModelRequest{CapabilityConfig: config, PriceTiers: []ChannelModelPriceTierRequest{
		makeTier("1080p", "plus"), makeTier("1080p", "ultra"),
	}}, "video", model.ChannelInterfaceRunningHubVideo, "workflow", nextID)
	if err == nil {
		t.Fatal("accepted duplicate 1080p price rules distinguished only by execution tier")
	}

	tiers, err := normalizeChannelModelPriceTiersWithIDs(ChannelModelRequest{CapabilityConfig: config, PriceTiers: []ChannelModelPriceTierRequest{
		makeTier("480p", "standard"), makeTier("720p", "standard"), makeTier("1080p", "plus"),
	}}, "video", model.ChannelInterfaceRunningHubVideo, "workflow", nextID)
	if err != nil || len(tiers) != 3 {
		t.Fatalf("distinct resolution price tiers = %#v, %v", tiers, err)
	}
	if batchSelectorsOverlapAtSamePriority(
		map[string]string{"vquality": "1080p", runningHubExecutionTierSelectorKey: "plus"},
		map[string]string{"vquality": "1080p", runningHubExecutionTierSelectorKey: "ultra"},
	) == false {
		t.Fatal("same public resolution with different compute tiers did not overlap")
	}
}

func TestRunningHubPriceTierExecutionTierIsPinnedIntoTaskCapabilitySnapshot(t *testing.T) {
	profile := DefaultModelCapabilityConfigForModel(string(model.ChannelInterfaceRunningHubVideo), "workflow")
	rawConfig := mustEncodeModelCapabilityConfig(t, profile)
	channelModel := &model.ChannelModel{
		Protocol: model.ChannelInterfaceRunningHubVideo, Capability: "video", CapabilityConfigJSON: rawConfig,
		PriceTiers: []model.ChannelModelPriceTier{{ID: "tier-1080", SelectorJSON: `{"vquality":"1080p","executionTier":"plus"}`, PriceConfigured: true, Enabled: true}},
	}
	snapshot, err := channelModelCapabilitySnapshotForPriceTier(channelModel, "tier-1080")
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := DecodeModelCapabilityConfig(snapshot)
	if err != nil || resolved.Video == nil || resolved.Video.ExecutionTier != "plus" {
		t.Fatalf("task capability snapshot = %#v, %v", resolved, err)
	}

	if _, err := channelModelCapabilitySnapshotForPriceTier(channelModel, "missing"); err == nil {
		t.Fatal("accepted a missing RunningHub price tier")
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
