package connector

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	v2 "github.com/conductorone/baton-sdk/pb/c1/connector/v2"
	resourceSdk "github.com/conductorone/baton-sdk/pkg/types/resource"
	"github.com/google/go-github/v93/github"
	"github.com/migueleliasweb/go-github-mock/src/mock"
	"github.com/stretchr/testify/require"
)

func TestAppResource(t *testing.T) {
	ctx := context.Background()

	installation := &github.Installation{
		ID:                  new(int64(42)),
		AppID:               new(int64(7)),
		AppSlug:             new("octo-app"),
		TargetType:          new("Organization"),
		RepositorySelection: new("all"),
		HTMLURL:             new("https://github.com/organizations/acme/settings/installations/42"),
		Account:             &github.User{Login: new("acme")},
	}
	parent := &v2.ResourceId{ResourceType: resourceTypeOrg.Id, Resource: "1"}

	resource, err := appResource(ctx, installation, parent)
	require.NoError(t, err)
	require.Equal(t, "octo-app", resource.DisplayName)
	require.Equal(t, "42", resource.Id.Resource)
	require.Equal(t, resourceTypeApp.Id, resource.Id.ResourceType)
	require.Equal(t, parent.Resource, resource.ParentResourceId.Resource)

	nhi, err := resourceSdk.GetNonHumanIdentityTrait(resource)
	require.NoError(t, err)
	require.Equal(t, v2.NonHumanIdentityTrait_NHI_TYPE_APP_REGISTRATION, nhi.GetNhiType())
	require.Equal(t, "github.app", nhi.GetNhiDetail())

	_, err = resourceSdk.GetAppTrait(resource)
	require.NoError(t, err)
	// profile is now a Resource-level attribute; read it via GetProfile.
	profile := resourceSdk.GetProfile(resource)
	appID, ok := resourceSdk.GetProfileInt64Value(profile, "app_id")
	require.True(t, ok)
	require.Equal(t, int64(7), appID)
	login, ok := resourceSdk.GetProfileStringValue(profile, "account_login")
	require.True(t, ok)
	require.Equal(t, "acme", login)
}

func TestAppListSkipsNullInstallations(t *testing.T) {
	ctx := context.Background()

	// Raw JSON so the null entry reaches go-github's decoder the way the
	// GitHub API sends it.
	client := mock.NewMockedHTTPClient(
		orgByIDHandler(),
		mock.WithRequestMatchHandler(
			mock.GetOrgsInstallationsByOrg,
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"total_count":2,"installations":[{"id":42,"app_id":7,"app_slug":"octo-app"},null]}`))
			}),
		),
	)
	gh := newTestGitHubClient(t, client)
	b := AppBuilder(gh, newOrgNameCache(gh))

	parent := &v2.ResourceId{ResourceType: resourceTypeOrg.Id, Resource: strconv.FormatInt(invitationTestOrgID, 10)}
	resources, _, err := b.List(ctx, parent, resourceSdk.SyncOpAttrs{Session: &noOpSessionStore{}})
	require.NoError(t, err)
	require.Len(t, resources, 1)
	require.Equal(t, "42", resources[0].Id.Resource)
}
