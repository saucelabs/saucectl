package job

import (
	"time"

	"github.com/saucelabs/saucectl/internal/report"
)

// StartOptions represents the options for starting a job in the Sauce Labs cloud.
type StartOptions struct {
	// DisplayName is used for local logging purposes only (e.g. console).
	DisplayName string `json:"-"`

	// PrevAttempts contains any previous attempts of the job.
	PrevAttempts []report.Attempt `json:"-"`

	// Timeout is used for local/per-suite timeout.
	Timeout   time.Duration `json:"-"`
	StartTime time.Time     `json:"startTime,omitempty"`

	User      string `json:"username"`
	AccessKey string `json:"accessKey"`

	App       string   `json:"app,omitempty"`
	OtherApps []string `json:"otherApps,omitempty"`

	Suite string `json:"suite,omitempty"`

	// FrameworkVersion contains the targeted version of the framework.
	// It should not be confused with RunnerVersion.
	FrameworkVersion string `json:"frameworkVersion,omitempty"`
	Framework        string `json:"framework,omitempty"`

	PlatformName    string `json:"platformName,omitempty"`
	PlatformVersion string `json:"platformVersion,omitempty"`

	NodeVersion string `json:"nodeVersion,omitempty"`

	Tunnel TunnelOptions `json:"tunnel,omitempty"`

	Experiments map[string]string `json:"experiments,omitempty"`

	// Job Metadata.

	Name  string   `json:"name,omitempty"`
	Build string   `json:"build,omitempty"`
	Tags  []string `json:"tags,omitempty"`

	// Job Access Control.

	Visibility string `json:"public,omitempty"`

	// Thresholds & Retries.

	Attempt          int `json:"-"`
	CurrentPassCount int `json:"-"`
	PassThreshold    int `json:"-"`

	Retries    int        `json:"-"`
	SmartRetry SmartRetry `json:"-"`

	// Cypress & Playwright & TestCafe only.

	BrowserName      string `json:"browserName,omitempty"`
	BrowserVersion   string `json:"browserVersion,omitempty"`
	TimeZone         string `json:"timeZone,omitempty"`
	RunnerVersion    string `json:"runnerVersion,omitempty"`
	ScreenResolution string `json:"screenResolution,omitempty"`

	// RDC & VMD only.

	TestApp           string                 `json:"testApp,omitempty"`
	DeviceName        string                 `json:"deviceName,omitempty"`
	DeviceOrientation string                 `json:"deviceOrientation"`
	TestOptions       map[string]interface{} `json:"testOptions,omitempty"`

	// RDC only.

	AppSettings       AppSettings        `json:"appSettings,omitempty"`
	DeviceID          string             `json:"deviceId,omitempty"`
	DeviceHasCarrier  bool               `json:"deviceHasCarrier,omitempty"`
	DevicePrivateOnly bool               `json:"devicePrivateOnly,omitempty"`
	DeviceType        string             `json:"deviceType,omitempty"`
	NetworkProfile    string             `json:"networkProfile,omitempty"`
	NetworkConditions *NetworkConditions `json:"networkConditions,omitempty"`
	RealDevice        bool               `json:"realDevice,omitempty"`
	TestsToRun        []string           `json:"testsToRun,omitempty"`
	TestsToSkip       []string           `json:"testsToSkip,omitempty"`
	RealDeviceKind    string             `json:"realDeviceKind,omitempty"`
	XCTestRunFile     string             `json:"xcTestRunFile,omitempty"`

	// VMD specific settings.

	ARMRequired bool              `json:"armRequired,omitempty"`
	Env         map[string]string `json:"-"`

	// CLI.

	ConfigFilePath string                 `json:"-"`
	CLIFlags       map[string]interface{} `json:"-"`
}

// NetworkConditions represents custom network throttling conditions for the RDC API
// request payload (JSON snake_case). This mirrors config.NetworkConditions which uses
// YAML camelCase tags for user-facing configuration files.
// See: https://docs.saucelabs.com/mobile-apps/features/network-throttling/
type NetworkConditions struct {
	DownloadSpeed *int `json:"download_speed,omitempty"`
	UploadSpeed   *int `json:"upload_speed,omitempty"`
	Latency       *int `json:"latency,omitempty"`
	Loss          *int `json:"loss,omitempty"`
}

// AppSettings represents mobile app settings.
type AppSettings struct {
	AudioCapture           *bool           `json:"audio_capture,omitempty"`
	InstrumentationEnabled *bool           `json:"instrumentation_enabled,omitempty"`
	Instrumentation        Instrumentation `json:"instrumentation,omitempty"`
	ResigningEnabled       *bool           `json:"resigning_enabled,omitempty"`
	Resigning              Resigning       `json:"resigning,omitempty"`
}

// Instrumentation represents mobile app instrumentation settings for Android.
type Instrumentation struct {
	ImageInjection              *bool `json:"image_injection,omitempty"`
	BypassScreenshotRestriction *bool `json:"bypass_screenshot_restriction,omitempty"`
	BiometricsInterception      *bool `json:"biometrics,omitempty"`
	Vitals                      *bool `json:"vitals,omitempty"`
	NetworkCapture              *bool `json:"network_capture,omitempty"`
	CrashReporting              *bool `json:"crash_reporting,omitempty"`
}

// Resigning represents mobile app instrumentation settings for iOS.
type Resigning struct {
	ImageInjection         *bool `json:"image_injection,omitempty"`
	SystemAlertsDelay      *bool `json:"sys_alerts_delay,omitempty"`
	GroupDirectory         *bool `json:"group_directory,omitempty"`
	BiometricsInterception *bool `json:"biometrics,omitempty"`
	Vitals                 *bool `json:"vitals,omitempty"`
	NetworkCapture         *bool `json:"network_capture,omitempty"`
	CrashReporting         *bool `json:"crash_reporting,omitempty"`
}

// TunnelOptions represents the options that configure the usage of a tunnel when running tests in the Sauce Labs cloud.
type TunnelOptions struct {
	Name  string `json:"name"`
	Owner string `json:"owner,omitempty"`
}

// SmartRetry represents the retry strategy.
type SmartRetry struct {
	FailedOnly bool `json:"-"`
}
