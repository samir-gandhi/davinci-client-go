package davinci

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	testProdHash   = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testTestHash   = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	testSecretHash = "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
)

func TestApplicationHashesDecodeEnabledResponse(t *testing.T) {
	var response ReadApp
	err := json.Unmarshal([]byte(`{
		"app": {
			"name": "example",
			"apiKeys": {
				"prod": "******",
				"test": "******",
				"prodHash": "`+testProdHash+`",
				"testHash": "`+testTestHash+`"
			},
			"oauth": {
				"enabled": true,
				"values": {
					"enabled": true,
					"clientSecret": "******",
					"clientSecretHash": "`+testSecretHash+`"
				}
			}
		}
	}`), &response)
	if err != nil {
		t.Fatalf("decode enabled response: %v", err)
	}

	app := response.App
	if app.APIKeys == nil || app.APIKeys.ProdHash == nil || *app.APIKeys.ProdHash != testProdHash {
		t.Fatal("production API-key fingerprint was not decoded")
	}
	if app.APIKeys.TestHash == nil || *app.APIKeys.TestHash != testTestHash {
		t.Fatal("test API-key fingerprint was not decoded")
	}
	if app.Oauth == nil || app.Oauth.Values == nil || app.Oauth.Values.ClientSecretHash == nil || *app.Oauth.Values.ClientSecretHash != testSecretHash {
		t.Fatal("OAuth client-secret fingerprint was not decoded")
	}
}

func TestApplicationHashesDecodeLegacyResponse(t *testing.T) {
	var response ReadApp
	err := json.Unmarshal([]byte(`{
		"app": {
			"name": "legacy",
			"apiKeys": {"prod": "******", "test": "******"},
			"oauth": {"enabled": true, "values": {"enabled": true, "clientSecret": "******"}}
		}
	}`), &response)
	if err != nil {
		t.Fatalf("decode legacy response: %v", err)
	}

	app := response.App
	if app.APIKeys == nil || app.APIKeys.ProdHash != nil || app.APIKeys.TestHash != nil {
		t.Fatal("legacy API-key hashes should be nil")
	}
	if app.Oauth == nil || app.Oauth.Values == nil || app.Oauth.Values.ClientSecretHash != nil {
		t.Fatal("legacy OAuth client-secret hash should be nil")
	}
}

func TestOauthForApplicationUpdateCopiesAndSanitizes(t *testing.T) {
	clearSecret := "permitted-clear-secret"
	secretHash := testSecretHash
	original := &Oauth{
		Enabled: true,
		Values: &OauthValues{
			Enabled:          true,
			ClientSecret:     &clearSecret,
			ClientSecretHash: &secretHash,
			AllowedScopes:    []string{"openid", "profile"},
			AllowedGrants:    []string{"authorizationCode"},
		},
	}

	actual := oauthForApplicationUpdate(original)
	if actual == original || actual.Values == original.Values {
		t.Fatal("update must copy OAuth and OAuth values")
	}
	if actual.Values.ClientSecretHash != nil {
		t.Fatal("update copy must remove the response fingerprint")
	}
	if actual.Values.ClientSecret == nil || *actual.Values.ClientSecret != clearSecret {
		t.Fatal("update copy must retain a permitted clear creation secret")
	}
	if len(actual.Values.AllowedScopes) != 2 || len(actual.Values.AllowedGrants) != 1 {
		t.Fatal("update copy must retain non-secret OAuth configuration")
	}
	if original.Values.ClientSecretHash == nil || *original.Values.ClientSecretHash != secretHash {
		t.Fatal("update sanitization mutated the caller's fingerprint")
	}
	if original.Values.ClientSecret == nil || *original.Values.ClientSecret != clearSecret {
		t.Fatal("update sanitization mutated the caller's secret")
	}
}

func TestOauthForApplicationUpdateNil(t *testing.T) {
	if actual := oauthForApplicationUpdate(nil); actual != nil {
		t.Fatal("nil OAuth should remain nil")
	}
}

func TestOauthForApplicationUpdateSerialization(t *testing.T) {
	clearSecret := "permitted-clear-secret"
	secretHash := testSecretHash
	appID := "app-id"
	payload := &AppUpdate{
		Name:          "updated-name",
		APIKeyEnabled: true,
		AppID:         &appID,
		Oauth: &Oauth{
			Enabled: true,
			Values: &OauthValues{
				Enabled:          true,
				ClientSecret:     &clearSecret,
				ClientSecretHash: &secretHash,
			},
		},
	}

	payloadFormatted := *payload
	payloadFormatted.AppID = nil
	payloadFormatted.Oauth = oauthForApplicationUpdate(payload.Oauth)
	body, err := json.Marshal(payloadFormatted)
	if err != nil {
		t.Fatalf("marshal update payload: %v", err)
	}
	serialized := string(body)
	if strings.Contains(serialized, "clientSecretHash") || strings.Contains(serialized, secretHash) {
		t.Fatal("serialized update contains a response fingerprint")
	}
	if !strings.Contains(serialized, `"clientSecret":"`+clearSecret+`"`) {
		t.Fatal("initialized-create secret serialization was not preserved")
	}
	if !strings.Contains(serialized, `"name":"updated-name"`) || !strings.Contains(serialized, `"apiKeyEnabled":true`) {
		t.Fatal("ordinary update fields were not preserved")
	}
	if payload.AppID == nil || payload.Oauth.Values.ClientSecretHash == nil {
		t.Fatal("serialization mutated the caller's payload")
	}
}
