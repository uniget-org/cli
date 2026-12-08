package tool

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"gitlab.com/uniget-org/cli/pkg/logging"
	"gitlab.com/uniget-org/cli/pkg/security"
)

type ToolVerifier interface {
	Verify() error
}

type ToolVerifierSigstoreBase struct {
	Issuer       string
	IssuerRegex  string
	Subject      string
	SubjectRegex string
}

type ToolVerifierSigstoreOci struct {
	ToolVerifierSigstoreBase
	Image string
}

type ToolVerifierSigstoreBlob struct {
	ToolVerifierSigstoreBase
	Blob   string
	Bundle string
}

func (t *Tool) CreateTemplatingVariables(arch, altArch string) map[string]string {
	variables := make(map[string]string)
	variables["name"] = t.Name
	variables["version"] = t.Version
	variables["arch"] = arch
	variables["alt_arch"] = altArch
	return variables
}

func (t *Tool) ResolveTemplate(templateString string, vars map[string]string) error {
	tmpl, err := template.New("asset").Parse(templateString)
	if err != nil {
		return fmt.Errorf("error parsing template: %w", err)
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, vars)
	if err != nil {
		return fmt.Errorf("error executing template: %w", err)
	}

	t.Source = buf.String()

	return nil
}

func (m *Tools) NewToolVerifierSigstore(templates map[string]string, vars map[string]string, verifier *ToolVerifierStruct) (ToolVerifier, error) {
	resolved := make(map[string]string, len(templates))
	for key, templateString := range templates {
		tmpl, err := template.New(key).Parse(templateString)
		if err != nil {
			return nil, fmt.Errorf("error parsing template for key %s: %w", key, err)
		}

		var buf bytes.Buffer
		err = tmpl.Execute(&buf, vars)
		if err != nil {
			return nil, fmt.Errorf("error executing template for key %s: %w", key, err)
		}

		resolved[key] = buf.String()
	}

	switch verifier.Type {
	case "sigstore-oci":
		return &ToolVerifierSigstoreOci{
			Image:        strings.TrimPrefix(resolved["asset"], "oci://"),
			Issuer:       verifier.Options["issuer"],
			IssuerRegex:  verifier.Options["issuerRegex"],
			Subject:      verifier.Options["subject"],
			SubjectRegex: verifier.Options["subjectRegex"],
		}, nil
	case "sigstore-blob":
		return &ToolVerifierSigstoreBlob{
			Blob:         resolved["asset"],
			Bundle:       resolved["bundle"],
			Issuer:       verifier.Options["issuer"],
			IssuerRegex:  verifier.Options["issuerRegex"],
			Subject:      verifier.Options["subject"],
			SubjectRegex: verifier.Options["subjectRegex"],
		}, nil
	default:
		return nil, fmt.Errorf("unsupported verifier type: %s", verifier.Type)
	}
}

func (v *ToolVerifierSigstoreOci) Verify() error {
	logging.Debugf("Verifying tool with image: %s", v.Image)
	_, err := security.VerifySignstoreBundleForContainerImage(
		v.Image,
		v.Issuer,
		v.IssuerRegex,
		v.Subject,
		v.SubjectRegex,
	)
	if err != nil {
		return fmt.Errorf("error verifying tool signature for %s: %w", v.Image, err)
	}

	return nil
}

func (v *ToolVerifierSigstoreBlob) Verify() error {
	logging.Debugf("Verifying tool with blob: %s and bundle: %s", v.Blob, v.Bundle)
	_, err := security.VerifySigstoreBundleForArtifact(
		v.Blob,
		v.Bundle,
		v.Issuer,
		v.IssuerRegex,
		v.Subject,
		v.SubjectRegex,
	)
	if err != nil {
		return fmt.Errorf("error verifying tool signature for blob %s: %w", v.Blob, err)
	}

	return nil
}
