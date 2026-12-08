/*
Copyright 2026 Keyfactor
Licensed under the Apache License, Version 2.0 (the "License"); you may
not use this file except in compliance with the License.  You may obtain a
copy of the License at http://www.apache.org/licenses/LICENSE-2.0.  Unless
required by applicable law or agreed to in writing, software distributed
under the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES
OR CONDITIONS OF ANY KIND, either express or implied. See the License for
thespecific language governing permissions and limitations under the
License.
*/

package v1

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// TestSystemDayOfWeek_UnmarshalJSON covers #185: Command returns weekly
// schedules with day names, and a numeric-only UnmarshalJSON failed the whole
// response with "json: cannot unmarshal string into Go value of type int32".
func TestSystemDayOfWeek_UnmarshalJSON(t *testing.T) {
	days := []struct {
		name string
		want SystemDayOfWeek
	}{
		{"Sunday", SYSTEMDAYOFWEEK_Sunday},
		{"Monday", SYSTEMDAYOFWEEK_Monday},
		{"Tuesday", SYSTEMDAYOFWEEK_Tuesday},
		{"Wednesday", SYSTEMDAYOFWEEK_Wednesday},
		{"Thursday", SYSTEMDAYOFWEEK_Thursday},
		{"Friday", SYSTEMDAYOFWEEK_Friday},
		{"Saturday", SYSTEMDAYOFWEEK_Saturday},
	}
	for _, d := range days {
		t.Run(d.name, func(t *testing.T) {
			var byName, byNumber, byLowerName SystemDayOfWeek
			if err := json.Unmarshal([]byte(`"`+d.name+`"`), &byName); err != nil {
				t.Fatalf("name %q: %v", d.name, err)
			}
			if err := json.Unmarshal([]byte(`"`+strings.ToLower(d.name)+`"`), &byLowerName); err != nil {
				t.Fatalf("lower-case name %q: %v", d.name, err)
			}
			numeric, _ := json.Marshal(int32(d.want))
			if err := json.Unmarshal(numeric, &byNumber); err != nil {
				t.Fatalf("number %s: %v", numeric, err)
			}
			if byName != d.want || byLowerName != d.want || byNumber != d.want {
				t.Errorf("got name=%d lower=%d number=%d, want %d", byName, byLowerName, byNumber, d.want)
			}
		})
	}
}

func TestSystemDayOfWeek_UnmarshalJSON_Invalid(t *testing.T) {
	for name, tc := range map[string]struct {
		in      string
		wantErr string
	}{
		"unknown name":        {`"Funday"`, "Could not map to enum SystemDayOfWeek"},
		"empty name":          {`""`, "Could not map to enum SystemDayOfWeek"},
		"numeric string":      {`"3"`, "Could not map to enum SystemDayOfWeek"},
		"out of range number": {`7`, "7 is not a valid SystemDayOfWeek"},
		"negative number":     {`-1`, "-1 is not a valid SystemDayOfWeek"},
		"boolean":             {`true`, "cannot unmarshal"},
		"object":              {`{}`, "cannot unmarshal"},
	} {
		t.Run(name, func(t *testing.T) {
			var d SystemDayOfWeek
			err := json.Unmarshal([]byte(tc.in), &d)
			if err == nil {
				t.Fatalf("Unmarshal(%s) = %d, want an error", tc.in, d)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Unmarshal(%s) error = %q, want it to contain %q", tc.in, err, tc.wantErr)
			}
		})
	}
}

// TestSystemDayOfWeek_MarshalStaysNumeric: requests keep sending the integer
// form the schema documents.
func TestSystemDayOfWeek_MarshalStaysNumeric(t *testing.T) {
	b, err := json.Marshal([]SystemDayOfWeek{SYSTEMDAYOFWEEK_Monday, SYSTEMDAYOFWEEK_Saturday})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `[1,6]` {
		t.Errorf("Marshal = %s, want [1,6]", b)
	}
}

// TestCertificateAuthorityResponse_WeeklyScheduleWithDayNames decodes the shape
// that broke every CA list call: a CA whose scan schedule has day names. One
// such CA used to fail the whole list response.
func TestCertificateAuthorityResponse_WeeklyScheduleWithDayNames(t *testing.T) {
	body := `[
	  {"Id": 1, "LogicalName": "plain-ca", "FullScan": {"Daily": {"Time": "2026-01-01T02:00:00Z"}}},
	  {"Id": 2, "LogicalName": "weekly-ca",
	   "FullScan": {"Weekly": {"Days": ["Monday", "Wednesday", 5]}},
	   "IncrementalScan": {"Weekly": {"Days": ["Sunday"]}}}
	]`
	var cas []CertificateAuthoritiesCertificateAuthorityResponse
	if err := json.Unmarshal([]byte(body), &cas); err != nil {
		t.Fatalf("decoding a CA list with day-name schedules: %v", err)
	}
	if len(cas) != 2 {
		t.Fatalf("decoded %d CAs, want 2", len(cas))
	}
	weekly := cas[1].FullScan.Weekly
	want := []SystemDayOfWeek{SYSTEMDAYOFWEEK_Monday, SYSTEMDAYOFWEEK_Wednesday, SYSTEMDAYOFWEEK_Friday}
	if got := weekly.GetDays(); !reflect.DeepEqual(got, want) {
		t.Errorf("FullScan weekly days = %v, want %v", got, want)
	}
	inc := cas[1].IncrementalScan.Weekly
	if got := inc.GetDays(); !reflect.DeepEqual(got, []SystemDayOfWeek{SYSTEMDAYOFWEEK_Sunday}) {
		t.Errorf("IncrementalScan weekly days = %v", got)
	}
}

// TestCSSCMSCoreEnumsClaimType_UnmarshalJSON: ClaimType has the same
// numeric-only decoder and named values, so it accepts its names too.
func TestCSSCMSCoreEnumsClaimType_UnmarshalJSON(t *testing.T) {
	for name, want := range map[string]CSSCMSCoreEnumsClaimType{
		"User":          CSSCMSCOREENUMSCLAIMTYPE_User,
		"Group":         CSSCMSCOREENUMSCLAIMTYPE_Group,
		"Computer":      CSSCMSCOREENUMSCLAIMTYPE_Computer,
		"OAuthOid":      CSSCMSCOREENUMSCLAIMTYPE_OAuthOid,
		"OAuthRole":     CSSCMSCOREENUMSCLAIMTYPE_OAuthRole,
		"OAuthSubject":  CSSCMSCOREENUMSCLAIMTYPE_OAuthSubject,
		"OAuthClientId": CSSCMSCOREENUMSCLAIMTYPE_OAuthClientId,
	} {
		var byName, byNumber CSSCMSCoreEnumsClaimType
		if err := json.Unmarshal([]byte(`"`+name+`"`), &byName); err != nil {
			t.Errorf("name %q: %v", name, err)
		}
		numeric, _ := json.Marshal(int32(want))
		if err := json.Unmarshal(numeric, &byNumber); err != nil {
			t.Errorf("number %s: %v", numeric, err)
		}
		if byName != want || byNumber != want {
			t.Errorf("%s: got name=%d number=%d, want %d", name, byName, byNumber, want)
		}
	}

	var c CSSCMSCoreEnumsClaimType
	if err := json.Unmarshal([]byte(`"NotAClaim"`), &c); err == nil || !strings.Contains(err.Error(), "Could not map") {
		t.Errorf("unknown name error = %v", err)
	}
	if err := json.Unmarshal([]byte(`99`), &c); err == nil || !strings.Contains(err.Error(), "not a valid") {
		t.Errorf("out of range number error = %v", err)
	}
}
