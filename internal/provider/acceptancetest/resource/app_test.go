package resource

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/clients/appclientv2"
	"github.com/mittwald/api-client-go/mittwaldv2/generated/schemas/appv2"
	"github.com/mittwald/terraform-provider-mittwald/internal/apiutils"
	"github.com/mittwald/terraform-provider-mittwald/internal/provider/providertesting"
)

// TestAccAppResourceInstallationPath verifies that a user-provided
// installation_path is passed through to the API on creation, that it is
// reflected back in installation_path_absolute, and that changing it forces
// replacement of the app resource (since the API only accepts
// installation_path on create).
func TestAccAppResourceInstallationPath(t *testing.T) {
	var app appv2.AppInstallation

	serverID := config.StringVariable(os.Getenv("MITTWALD_ACCTEST_SERVER_ID"))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			providertesting.TestAccPreCheck(t)
		},
		ProtoV6ProviderFactories: providertesting.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAppResourceInstallationPathConfig("Test Static App", "/custom-install-path"),
				ConfigVariables: map[string]config.Variable{
					"server_id": serverID,
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mittwald_app.test", "installation_path", "/custom-install-path"),
					testAccCheckAppInstallationPathAbsoluteEndsWith("mittwald_app.test", "/custom-install-path"),
					testAccAssertAppInstallationPathMatches("mittwald_app.test", &app, "/custom-install-path"),
				),
			},
			// Changing installation_path must force replacement, since the API
			// only accepts it on create.
			{
				Config: testAccAppResourceInstallationPathConfig("Test Static App", "/other-install-path"),
				ConfigVariables: map[string]config.Variable{
					"server_id": serverID,
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("mittwald_app.test", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mittwald_app.test", "installation_path", "/other-install-path"),
					testAccCheckAppInstallationPathAbsoluteEndsWith("mittwald_app.test", "/other-install-path"),
					testAccAssertAppInstallationPathMatches("mittwald_app.test", &app, "/other-install-path"),
				),
			},
		},
	})
}

// TestAccAppResourceInstallationPathServerAssigned verifies that when
// installation_path is omitted, the server-assigned path is kept in the plan,
// so that updating an unrelated attribute does not force replacement.
func TestAccAppResourceInstallationPathServerAssigned(t *testing.T) {
	serverID := config.StringVariable(os.Getenv("MITTWALD_ACCTEST_SERVER_ID"))

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			providertesting.TestAccPreCheck(t)
		},
		ProtoV6ProviderFactories: providertesting.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAppResourceInstallationPathConfig("Test Static App", ""),
				ConfigVariables: map[string]config.Variable{
					"server_id": serverID,
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrWith("mittwald_app.test", "installation_path", func(value string) error {
						if value == "" {
							return fmt.Errorf("expected installation_path to be assigned by the server")
						}
						return nil
					}),
				),
			},
			{
				Config: testAccAppResourceInstallationPathConfig("Test Static App (updated)", ""),
				ConfigVariables: map[string]config.Variable{
					"server_id": serverID,
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("mittwald_app.test", plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// testAccAppResourceInstallationPathConfig renders an app config; an empty
// installationPath omits the attribute entirely.
func testAccAppResourceInstallationPathConfig(appDesc, installationPath string) string {
	installationPathAttr := ""
	if installationPath != "" {
		installationPathAttr = fmt.Sprintf("installation_path  = %q", installationPath)
	}

	return fmt.Sprintf(`
variable "server_id" {
  type = string
}

resource "mittwald_project" "test" {
	server_id   = var.server_id
	description = "terraform_app_installation_path_test"
}

resource "mittwald_app" "test" {
	project_id         = mittwald_project.test.id
	description        = "%[1]s"
	app                = "static"
	version            = "1.0.0"
	auto_updates_activated = false
	%[2]s
}
`, appDesc, installationPathAttr)
}

// testAccCheckAppInstallationPathAbsoluteEndsWith asserts that
// installation_path_absolute (the project's web root followed by the relative
// installation path) ends with the given relative path.
func testAccCheckAppInstallationPathAbsoluteEndsWith(resourceName, relativePath string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(resourceName, "installation_path_absolute", func(value string) error {
		if !strings.HasSuffix(value, relativePath) {
			return fmt.Errorf("expected installation_path_absolute to end with '%s', got '%s'", relativePath, value)
		}
		return nil
	})
}

func testAccAssertAppInstallationPathMatches(resourceName string, out *appv2.AppInstallation, expectedPath string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %s not found", resourceName)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		client := providertesting.TestClient().App()

		app, err := apiutils.PollRequest(ctx, apiutils.PollOpts{}, client.GetAppinstallation, appclientv2.GetAppinstallationRequest{AppInstallationID: rs.Primary.ID})
		if err != nil {
			return fmt.Errorf("error while polling for app %s: %w", rs.Primary.ID, err)
		}

		if app.InstallationPath != expectedPath {
			return fmt.Errorf("expected installation path to be '%s', got '%s'", expectedPath, app.InstallationPath)
		}

		*out = *app
		return nil
	}
}
