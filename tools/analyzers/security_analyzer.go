// Package analyzers provides security analysis
package analyzers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/vertikon/mcp-workforce-time/pkg/logger"
	"go.uber.org/zap"
)

// SecurityVulnerability represents a security vulnerability
type SecurityVulnerability struct {
	Type        string    `json:"type"`     // "secret", "injection", "xss", "auth", "crypto"
	Severity    string    `json:"severity"` // "critical", "high", "medium", "low"
	File        string    `json:"file"`
	Line        int       `json:"line"`
	Column      int       `json:"column"`
	Message     string    `json:"message"`
	Rule        string    `json:"rule"`
	Description string    `json:"description"`
	Remediation string    `json:"remediation"`
	Timestamp   time.Time `json:"timestamp"`
}

// SecurityReport represents a security analysis report
type SecurityReport struct {
	ProjectPath     string                  `json:"project_path"`
	AnalyzedAt      time.Time               `json:"analyzed_at"`
	Duration        time.Duration           `json:"duration"`
	Summary         SecuritySummary         `json:"summary"`
	Vulnerabilities []SecurityVulnerability `json:"vulnerabilities"`
	Recommendations []string                `json:"recommendations"`
}

// SecuritySummary provides summary statistics
type SecuritySummary struct {
	TotalVulnerabilities int     `json:"total_vulnerabilities"`
	Critical             int     `json:"critical"`
	High                 int     `json:"high"`
	Medium               int     `json:"medium"`
	Low                  int     `json:"low"`
	SecurityScore        float64 `json:"security_score"` // 0-100
}

// SecurityAnalyzer analyzes code security
type SecurityAnalyzer struct {
	logger      *zap.Logger
	config      *SecurityConfig
	secretRegex *regexp.Regexp
}

// SecurityConfig holds configuration for security analysis
type SecurityConfig struct {
	ExcludePaths         []string `json:"exclude_paths"`
	EnableSecretCheck    bool     `json:"enable_secret_check"`
	EnableInjectionCheck bool     `json:"enable_injection_check"`
	EnableAuthCheck      bool     `json:"enable_auth_check"`
	EnableCryptoCheck    bool     `json:"enable_crypto_check"`
}

// DefaultSecurityConfig returns default security configuration
func DefaultSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		ExcludePaths:         []string{".git", "vendor", "node_modules", ".crush"},
		EnableSecretCheck:    true,
		EnableInjectionCheck: true,
		EnableAuthCheck:      true,
		EnableCryptoCheck:    true,
	}
}

// NewSecurityAnalyzer creates a new security analyzer
func NewSecurityAnalyzer(config *SecurityConfig) *SecurityAnalyzer {
	if config == nil {
		config = DefaultSecurityConfig()
	}

	// Common secret patterns
	secretPattern := `(?i)(password|passwd|pwd|secret|api[_-]?key|apikey|access[_-]?token|auth[_-]?token|private[_-]?key|privatekey|secret[_-]?key|secretkey)\s*[=:]\s*["']?([a-zA-Z0-9+/=]{20,})["']?`

	return &SecurityAnalyzer{
		logger:      logger.Get(),
		config:      config,
		secretRegex: regexp.MustCompile(secretPattern),
	}
}

// Analyze analyzes security in a directory
func (sa *SecurityAnalyzer) Analyze(ctx context.Context, projectPath string) (*SecurityReport, error) {
	startTime := time.Now()
	sa.logger.Info("Starting security analysis", zap.String("path", projectPath))

	report := &SecurityReport{
		ProjectPath:     projectPath,
		AnalyzedAt:      startTime,
		Vulnerabilities: []SecurityVulnerability{},
		Recommendations: []string{},
	}

	// Walk through files
	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check exclusions
		if sa.shouldExclude(path) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Analyze Go files and config files
		if !info.IsDir() {
			ext := filepath.Ext(path)
			if ext == ".go" || ext == ".yaml" || ext == ".yml" || ext == ".json" || ext == ".env" {
				vulns := sa.analyzeFile(ctx, path)
				report.Vulnerabilities = append(report.Vulnerabilities, vulns...)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	// Calculate summary
	report.Summary.TotalVulnerabilities = len(report.Vulnerabilities)
	for _, vuln := range report.Vulnerabilities {
		switch vuln.Severity {
		case "critical":
			report.Summary.Critical++
		case "high":
			report.Summary.High++
		case "medium":
			report.Summary.Medium++
		case "low":
			report.Summary.Low++
		}
	}

	// Calculate security score
	report.Summary.SecurityScore = sa.calculateSecurityScore(report)

	// Generate recommendations
	report.Recommendations = sa.generateRecommendations(report)

	report.Duration = time.Since(startTime)
	sa.logger.Info("Security analysis completed",
		zap.Int("vulnerabilities", len(report.Vulnerabilities)),
		zap.Float64("security_score", report.Summary.SecurityScore),
		zap.Duration("duration", report.Duration))

	return report, nil
}

// analyzeFile analyzes a single file for security issues
func (sa *SecurityAnalyzer) analyzeFile(ctx context.Context, filePath string) []SecurityVulnerability {
	vulns := []SecurityVulnerability{}

	content, err := os.ReadFile(filePath)
	if err != nil {
		sa.logger.Warn("Failed to read file", zap.String("file", filePath), zap.Error(err))
		return vulns
	}

	lines := strings.Split(string(content), "\n")

	// Check for secrets
	if sa.config.EnableSecretCheck {
		for i, line := range lines {
			if matches := sa.secretRegex.FindStringSubmatch(line); matches != nil {
				vulns = append(vulns, SecurityVulnerability{
					Type:        "secret",
					Severity:    "critical",
					File:        filePath,
					Line:        i + 1,
					Column:      strings.Index(line, matches[0]) + 1,
					Message:     fmt.Sprintf("Potential secret detected: %s", matches[1]),
					Rule:        "hardcoded-secret",
					Description: "Hardcoded secrets should never be committed to version control",
					Remediation: "Use environment variables or a secrets management system",
				})
			}
		}
	}

	// Check for SQL injection patterns
	if sa.config.EnableInjectionCheck {
		sqlInjectionPattern := regexp.MustCompile(`(?i)(fmt\.Sprintf|fmt\.Printf|strings\.Join|strings\.Replace).*SELECT|INSERT|UPDATE|DELETE|DROP|CREATE`)
		for i, line := range lines {
			if sqlInjectionPattern.MatchString(line) {
				vulns = append(vulns, SecurityVulnerability{
					Type:        "injection",
					Severity:    "high",
					File:        filePath,
					Line:        i + 1,
					Message:     "Potential SQL injection vulnerability",
					Rule:        "sql-injection",
					Description: "String concatenation with SQL queries can lead to SQL injection",
					Remediation: "Use parameterized queries or prepared statements",
				})
			}
		}
	}

	// Check for weak crypto
	if sa.config.EnableCryptoCheck {
		weakCryptoPattern := regexp.MustCompile(`(?i)(md5|sha1|des|rc4)`)
		for i, line := range lines {
			if weakCryptoPattern.MatchString(line) {
				vulns = append(vulns, SecurityVulnerability{
					Type:        "crypto",
					Severity:    "medium",
					File:        filePath,
					Line:        i + 1,
					Message:     "Weak cryptographic algorithm detected",
					Rule:        "weak-crypto",
					Description: "MD5, SHA1, DES, and RC4 are considered weak and should not be used",
					Remediation: "Use SHA-256 or stronger algorithms",
				})
			}
		}
	}

	// Check for authentication issues
	if sa.config.EnableAuthCheck {
		authPattern := regexp.MustCompile(`(?i)(password|token|auth).*==.*["']|if.*password.*==`)
		for i, line := range lines {
			if authPattern.MatchString(line) && strings.Contains(line, "==") {
				vulns = append(vulns, SecurityVulnerability{
					Type:        "auth",
					Severity:    "high",
					File:        filePath,
					Line:        i + 1,
					Message:     "Potential insecure authentication check",
					Rule:        "insecure-auth",
					Description: "Direct string comparison for authentication is insecure",
					Remediation: "Use constant-time comparison functions like crypto/subtle",
				})
			}
		}
	}

	return vulns
}

// shouldExclude checks if path should be excluded
func (sa *SecurityAnalyzer) shouldExclude(path string) bool {
	for _, exclude := range sa.config.ExcludePaths {
		if strings.Contains(path, exclude) {
			return true
		}
	}
	return false
}

// calculateSecurityScore calculates security score (0-100)
func (sa *SecurityAnalyzer) calculateSecurityScore(report *SecurityReport) float64 {
	score := 100.0

	// Deduct points for vulnerabilities
	score -= float64(report.Summary.Critical) * 20.0
	score -= float64(report.Summary.High) * 10.0
	score -= float64(report.Summary.Medium) * 5.0
	score -= float64(report.Summary.Low) * 1.0

	// Ensure score is between 0 and 100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}

// generateRecommendations generates security recommendations
func (sa *SecurityAnalyzer) generateRecommendations(report *SecurityReport) []string {
	recommendations := []string{}

	if report.Summary.Critical > 0 {
		recommendations = append(recommendations, "Immediately address critical vulnerabilities")
	}

	if report.Summary.High > 0 {
		recommendations = append(recommendations, "Review and fix high-severity vulnerabilities")
	}

	secretCount := 0
	for _, vuln := range report.Vulnerabilities {
		if vuln.Type == "secret" {
			secretCount++
		}
	}

	if secretCount > 0 {
		recommendations = append(recommendations, fmt.Sprintf("Remove %d hardcoded secrets and use environment variables", secretCount))
	}

	if report.Summary.SecurityScore < 70 {
		recommendations = append(recommendations, "Consider implementing a security review process")
		recommendations = append(recommendations, "Enable automated security scanning in CI/CD")
	}

	return recommendations
}
