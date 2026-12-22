package cli

import "strings"

// Version mappings are an explicit catalog contract, never inferred from branch names.
type recipeEngineConfig struct {
	Ref            string        `json:"ref"`
	Env            *recipeCLIEnv `json:"env,omitempty"`
	InstallCommand *string       `json:"installCommand,omitempty"`
	RunCommand     *string       `json:"runCommand,omitempty"`
}

func recipeEngineOverride(base recipeCLIConfig, variant recipeEngineConfig) recipeCLIConfig {
	base.EngineVersions = nil
	if variant.Env != nil {
		base.Env = *variant.Env
	}
	if variant.InstallCommand != nil {
		base.InstallCommand = *variant.InstallCommand
	}
	if variant.RunCommand != nil {
		base.RunCommand = *variant.RunCommand
	}
	return base
}

func (a *App) selectRecipeEngine(recipe recipeDetail, ref, region string) (recipeDetail, engineSelection, error) {
	selection := engineSelection{Region: region}
	version, err := a.explicitEngineVersion()
	if err != nil {
		return recipe, selection, err
	}
	if err = validateRecipeCLIConfig(recipe.CLI); err != nil {
		return recipe, selection, err
	}
	variants := recipe.CLI.EngineVersions
	if len(variants) == 0 {
		if version != "" || ref != "" {
			return recipe, selection, &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "This recipe has not declared engine-version mappings. Omit --engine-version, AGORA_ENGINE_VERSION and --ref to retain its existing workflow, or choose a version-aware recipe or quickstart."}
		}
		return recipe, selection, nil
	}
	if recipe.Type != "ai" {
		return recipe, selection, invalidRecipeResponse("engineVersions is supported only for ai recipes")
	}
	refVersion := ""
	if ref != "" {
		for v, variant := range variants {
			if variant.Ref == ref {
				refVersion = v
			}
		}
		if refVersion == "" {
			return recipe, selection, &cliError{Code: "ENGINE_VERSION_CONFLICT", Message: "The ref is not declared by this recipe. Use a ref from recipes show or omit --ref to select the declared engine version."}
		}
		if version != "" && version != refVersion {
			return recipe, selection, &cliError{Code: "ENGINE_VERSION_CONFLICT", Message: "The recipe ref and engine version select different versions. Use the matching catalog ref or omit --ref."}
		}
	}
	if version == "" {
		version = refVersion
	}
	if region == regionCN {
		if version == "3" {
			return recipe, selection, engineCNError()
		}
		if version == "" {
			version = "2"
		}
	}
	if version == "" && engineVersionValid(a.cfg.EngineVersion) {
		version = a.cfg.EngineVersion
	}
	if version == "" {
		version = "3"
		if _, ok := variants[version]; !ok {
			version = "2"
		}
	}
	variant, ok := variants[version]
	if !ok {
		return recipe, selection, &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "This recipe does not declare the selected engine version. Check agora recipes show and explicitly select a supported version."}
	}
	config := recipeEngineOverride(*recipe.CLI, variant)
	recipe.CLI = &config
	selection.EngineVersion = version
	selection.Ref = variant.Ref
	return recipe, selection, nil
}

func recipeEngineGuidance(selection engineSelection, slug string) map[string]any {
	return map[string]any{"engineVersion": selection.EngineVersion, "ref": selection.Ref, "region": selection.Region, "scope": "local recipe; does not migrate existing apps or change the remote project", "versionCommand": "agora recipes show " + slug + " --json", "defaultCommand": "agora config update --engine-version 2", "message": "Using the recipe's declared v" + selection.EngineVersion + " ref. Select --engine-version 2 or 3 when supported by this recipe; existing applications are not migrated."}
}

func validateRecipeEngineVersions(config *recipeCLIConfig) error {
	refs := map[string]bool{}
	for version, variant := range config.EngineVersions {
		if !engineVersionValid(version) {
			return invalidRecipeResponse("cli.engineVersions keys must be 2 or 3")
		}
		if strings.TrimSpace(variant.Ref) == "" || validateGitRef(variant.Ref) != nil {
			return invalidRecipeResponse("cli.engineVersions ref must be a valid nonempty git ref")
		}
		if refs[variant.Ref] {
			return invalidRecipeResponse("cli.engineVersions refs must identify distinct versions")
		}
		refs[variant.Ref] = true
		effective := recipeEngineOverride(*config, variant)
		if err := validateRecipeCLIConfig(&effective); err != nil {
			return err
		}
	}
	return nil
}
