package geoproto_test

// Guards for promises the contract makes that buf can't check: every result
// carries its provenance, the normalized result keeps its shape, and no
// response ever carries a key or token except the one that creates it.

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	geov1 "github.com/aidenappl/geo-proto/gen/go/geo/v1"
)

// provenance is what every result must carry, whichever engine answered.
var provenance = []protoreflect.Name{"source", "data_version", "attribution"}

// results are the messages lookups answer with.
var results = []protoreflect.Message{
	(&geov1.Place{}).ProtoReflect(),
	(&geov1.IpLocation{}).ProtoReflect(),
}

func TestResultsCarryProvenance(t *testing.T) {
	for _, m := range results {
		for _, name := range provenance {
			if m.Descriptor().Fields().ByName(name) == nil {
				t.Errorf("%s has no %s: every result says where it came from", m.Descriptor().FullName(), name)
			}
		}
	}
}

// TestPlaceShape pins the normalized result every engine maps to (APL-729).
func TestPlaceShape(t *testing.T) {
	want := map[protoreflect.Message][]string{
		(&geov1.Place{}).ProtoReflect(): {
			"label", "components", "position", "bbox", "match_level", "confidence",
			"source", "data_version", "attribution",
		},
		(&geov1.AddressComponents{}).ProtoReflect(): {
			"house_number", "street", "locality", "county", "region", "region_code",
			"postcode", "country", "country_code",
		},
	}
	for m, names := range want {
		for _, n := range names {
			if m.Descriptor().Fields().ByName(protoreflect.Name(n)) == nil {
				t.Errorf("%s has no field %q", m.Descriptor().FullName(), n)
			}
		}
	}
}

// TestEveryLookupAnswersPlaces checks each GeocodeService response holds
// Places, so no engine can answer in its own shape.
func TestEveryLookupAnswersPlaces(t *testing.T) {
	for _, m := range []protoreflect.Message{
		(&geov1.ForwardResponse{}).ProtoReflect(),
		(&geov1.StructuredResponse{}).ProtoReflect(),
		(&geov1.ReverseResponse{}).ProtoReflect(),
		(&geov1.AutocompleteResponse{}).ProtoReflect(),
	} {
		f := m.Descriptor().Fields().ByName("results")
		if f == nil || !f.IsList() || f.Message() == nil || f.Message().FullName() != "geo.v1.Place" {
			t.Errorf("%s.results must be repeated geo.v1.Place", m.Descriptor().FullName())
		}
	}
}

// secretFields may appear in requests only.
var secretFields = map[protoreflect.Name]bool{"token": true, "api_key_secret": true, "password": true}

// shownOnce are the secrets a response may carry, each only on the response
// that creates it: nothing else may answer with a field of these names.
var shownOnce = map[protoreflect.Name][]protoreflect.FullName{
	"key":            {"geo.v1.CreateKeyResponse"},
	"secret":         {"geo.v1.CreatePersonalTokenResponse"},
	"frontend_token": {"geo.v1.MintFrontendTokenResponse"},
}

func TestShownOnceSecretsExist(t *testing.T) {
	for name, msgs := range shownOnce {
		for _, m := range msgs {
			d, err := protoregistry.GlobalFiles.FindDescriptorByName(m)
			md, ok := d.(protoreflect.MessageDescriptor)
			if err != nil || !ok || md.Fields().ByName(name) == nil {
				t.Errorf("shownOnce lists %s.%s, which does not exist", m, name)
			}
		}
	}
}

func TestResponsesNeverCarrySecrets(t *testing.T) {
	var services []protoreflect.ServiceDescriptor
	protoregistry.GlobalFiles.RangeFilesByPackage("geo.v1", func(fd protoreflect.FileDescriptor) bool {
		for i := 0; i < fd.Services().Len(); i++ {
			services = append(services, fd.Services().Get(i))
		}
		return true
	})
	if len(services) != 10 {
		t.Fatalf("found %d services in geo.v1, want 10: update this test when adding one", len(services))
	}
	for _, s := range services {
		for i := 0; i < s.Methods().Len(); i++ {
			m := s.Methods().Get(i)
			walk(t, m.Output(), string(m.FullName()), map[protoreflect.FullName]bool{})
		}
	}
}

func walk(t *testing.T, md protoreflect.MessageDescriptor, path string, seen map[protoreflect.FullName]bool) {
	if seen[md.FullName()] {
		return
	}
	seen[md.FullName()] = true
	for i := 0; i < md.Fields().Len(); i++ {
		f := md.Fields().Get(i)
		p := path + "." + string(f.Name())
		if secretFields[f.Name()] {
			t.Errorf("%s: responses must never carry %q", p, f.Name())
		}
		if allowed, ok := shownOnce[f.Name()]; ok && !md.IsMapEntry() && !slices.Contains(allowed, md.FullName()) {
			t.Errorf("%s: only %v may carry %q, a secret shown once", p, allowed, f.Name())
		}
		if f.Message() != nil {
			walk(t, f.Message(), p, seen)
		}
		if f.IsMap() && f.MapValue().Message() != nil {
			walk(t, f.MapValue().Message(), p, seen)
		}
	}
}
