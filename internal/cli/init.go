package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// defaultInitFeatures returns the features enabled on a freshly created
// Agora project when no `--feature` flags are passed. Sourced from the
// canonical feature catalog so adding a new feature in features.go
// flows here automatically.
func defaultInitFeatures() []string {
	return featureIDs()
}

func initNextSteps(template quickstartTemplate, targetDir string) []string {
	dir := filepath.Base(targetDir)
	if template.AppDir != "" {
		dir = platformShellPath(filepath.Join(targetDir, template.AppDir))
	}
	steps := []string{"cd " + dir}
	if template.AppDir != "" {
		steps = append(steps, template.AdditionalSteps...)
	}
	if template.InstallCommand != "" {
		steps = append(steps, template.InstallCommand)
	}
	if template.RunCommand != "" {
		steps = append(steps, template.RunCommand)
	}
	if template.AppDir == "" {
		steps = append(steps, template.AdditionalSteps...)
	}
	return steps
}

func (a *App) buildInitCommand() *cobra.Command {
	var templateID string
	var recipeID string
	var scenario string
	var ref string
	var dir string
	var existingProject string
	var rtmDataCenter string
	var features []string
	var agentRules []string
	var newProject bool
	cmd := &cobra.Command{
		Use:   "init <name>",
		Short: "Create a project and initialize an official quickstart or recipe",
		Long: `Init is the recommended onboarding command.

By default it reuses your existing Agora project — preferring one named "Default Project". In interactive sessions without a Default Project, init shows your existing projects and a create-new option. Non-interactive runs fall back to the most recent project. A new project is created when no projects exist yet or when --new-project is passed.

Use --project to bind to a specific existing project by name or ID.
Use --new-project to always create a fresh project regardless of existing ones.
Use --recipe to clone an official Agora recipe instead of a built-in quickstart.
Use --feature to specify which features to enable on a newly created project (repeatable).`,
		Example: example(`
  agora init my-nextjs-demo --template nextjs
  agora init my-agent --recipe tool-calling
  agora init my-python-demo --template python
  agora init my-go-demo --template go --project my-existing-project
  agora init my-rtm-demo --template nextjs --new-project --rtm-data-center AP
  agora init my-rtm-demo --template nextjs --new-project --feature rtc --feature rtm
`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
				return &cliError{Message: "directory name is required", Code: "INIT_NAME_REQUIRED"}
			}
			if strings.TrimSpace(templateID) != "" && strings.TrimSpace(recipeID) != "" {
				return &cliError{Message: "--template and --recipe cannot be used together.", Code: "INIT_SOURCE_CONFLICT"}
			}
			if strings.TrimSpace(templateID) == "" && strings.TrimSpace(recipeID) == "" {
				selected, err := a.selectInitTemplate(cmd, scenario)
				if err != nil {
					return err
				}
				templateID = selected
			}
			if recipeID != "" && (a.rootEngineVersion != "" || strings.TrimSpace(a.env["AGORA_ENGINE_VERSION"]) != "") {
				return &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "Recipes do not yet declare engine-version compatibility. Omit --engine-version to preserve the recipe workflow, or use --template with an explicit engine version."}
			}
			if recipeID != "" && (scenario != "" || ref != "") {
				return &cliError{Message: "--scenario is only valid with a quickstart template.", Code: "INIT_SOURCE_CONFLICT"}
			}
			targetDir := dir
			if strings.TrimSpace(targetDir) == "" {
				targetDir = args[0]
			}
			// Interactive reuse confirmation: only when TTY+pretty+not-CI, no
			// explicit --project, and not --new-project. Silent reuse stays the
			// default for --json / CI / non-TTY agent runs.
			promptForReuse := strings.TrimSpace(existingProject) == "" &&
				!newProject &&
				!a.noInput() &&
				a.resolveOutputMode(cmd) != outputJSON &&
				!isCIEnvironment(a.osEnv) &&
				isTTY(os.Stdin)
			progress := jsonProgressFor(a, cmd, "init")
			op := analyticsFor(cmd)
			op.beginStage(analyticsStageSourceResolve)
			var result map[string]any
			var err error
			if strings.TrimSpace(recipeID) != "" {
				recipe, recipeErr := a.getRecipe(recipeID)
				if recipeErr != nil {
					return recipeErr
				}
				result, err = a.initRecipeProject(args[0], targetDir, recipe, existingProject, features, rtmDataCenter, newProject, promptForReuse, cmd.ErrOrStderr(), os.Stdin, progress, op)
			} else {
				template, selectErr := selectQuickstartDefinition(templateID, scenario)
				if selectErr != nil {
					return selectErr
				}
				remember := false
				region, regionErr := a.engineRegion()
				if regionErr != nil {
					return regionErr
				}
				if (template.Scenario == "voice-agent" || template.Scenario == "platform") && region == regionGlobal && a.rootEngineVersion == "" && strings.TrimSpace(a.env["AGORA_ENGINE_VERSION"]) == "" && !engineVersionValid(a.cfg.EngineVersion) && ref == "" {
					remember = true
					if !a.noInput() && a.resolveOutputMode(cmd) != outputJSON && !isCIEnvironment(a.osEnv) && isTTY(os.Stdin) && template.Scenario != "platform" {
						choice, promptErr := promptEngineVersion(os.Stdin, cmd.ErrOrStderr())
						if promptErr != nil {
							return promptErr
						}
						a.rootEngineVersion = choice
					}
				}
				result, err = a.initProject(args[0], targetDir, template, existingProject, features, rtmDataCenter, newProject, promptForReuse, cmd.ErrOrStderr(), os.Stdin, progress, op, ref)
				if err == nil && remember {
					if saveErr := a.rememberEngineVersion(asString(result["engineVersion"])); saveErr != nil {
						return saveErr
					}
				}
			}
			if err != nil {
				return err
			}
			if len(agentRules) > 0 {
				op.beginStage(analyticsStageAgentRulesWrite)
				written, err := writeAgentRules(asString(result["path"]), agentRules)
				if err != nil {
					return err
				}
				result["agentRules"] = written
			}
			op.completeStage(nil)
			return renderResult(cmd, "init", result)
		},
	}
	cmd.Flags().StringVar(&templateID, "template", "", "quickstart template ID to use")
	a.instrumentAnalytics(cmd, "init")
	cmd.Flags().StringVar(&recipeID, "recipe", "", "official Agora recipe slug (run agora recipes list to discover slugs)")
	cmd.Flags().StringVar(&ref, "ref", "", "quickstart git ref; use v3 for Platform before upstream merge")
	cmd.Flags().StringVar(&scenario, "scenario", "", "quickstart scenario; omitted selects the template default")
	cmd.Flags().StringVar(&dir, "dir", "", "target directory for the cloned quickstart; defaults to <name>")
	cmd.Flags().StringVar(&existingProject, "project", "", "existing project ID or exact project name to bind to")
	cmd.Flags().StringVar(&rtmDataCenter, "rtm-data-center", "", "RTM data center to configure when rtm is enabled on a newly created project (CN, NA, EU, or AP); defaults to NA")
	cmd.Flags().StringArrayVar(&features, "feature", nil, "select features for new projects (repeatable); explicit values override scenario defaults; omitted uses scenario defaults; ignored when reusing a project; convoai also enables rtm")
	cmd.Flags().StringArrayVar(&agentRules, "add-agent-rules", nil, "write AI agent rules into the quickstart (repeatable: cursor, claude, windsurf)")
	cmd.Flags().BoolVar(&newProject, "new-project", false, "always create a new Agora project instead of reusing an existing one")
	_ = cmd.RegisterFlagCompletionFunc("template", completeQuickstartTemplateIDs)
	_ = cmd.RegisterFlagCompletionFunc("scenario", completeQuickstartScenarios)
	return cmd
}

func (a *App) selectInitTemplate(cmd *cobra.Command, scenarios ...string) (string, error) {
	scenario := ""
	if len(scenarios) > 0 {
		scenario = scenarios[0]
	}
	if a.noInput() {
		return "", &cliError{Message: "init source is required. Pass `--template`, pass `--recipe`, or run `agora quickstart list` / `agora recipes list`.", Code: "INIT_SOURCE_REQUIRED"}
	}
	if a.resolveOutputMode(cmd) == outputJSON || isCIEnvironment(a.osEnv) || !isTTY(os.Stdin) {
		return "", &cliError{Message: "init source is required. Pass `--template`, pass `--recipe`, or run `agora quickstart list` / `agora recipes list`.", Code: "INIT_SOURCE_REQUIRED"}
	}
	templates := []quickstartTemplate{}
	for _, template := range quickstartTemplates() {
		if template.Available && template.SupportsInit && ((scenario == "" && template.DefaultScenario) || (scenario != "" && template.Scenario == scenario)) {
			templates = append(templates, template)
		}
	}
	if len(templates) == 0 {
		return "", &cliError{Message: "no init-compatible quickstart templates are available.", Code: "QUICKSTART_TEMPLATE_UNAVAILABLE"}
	}
	out := cmd.ErrOrStderr()
	fmt.Fprintln(out, "Choose a quickstart template:")
	for index, template := range templates {
		fmt.Fprintf(out, "  %d. %s (%s)\n", index+1, template.Template, template.Title)
	}
	fmt.Fprint(out, "Template: ")
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return templates[0].Template, nil
	}
	if index, err := strconv.Atoi(answer); err == nil && index >= 1 && index <= len(templates) {
		return templates[index-1].Template, nil
	}
	if definition, err := selectQuickstartDefinition(answer, scenario); err == nil {
		return definition.Template, nil
	}
	return "", &cliError{Message: fmt.Sprintf("unknown quickstart template %q. Run `agora quickstart list` to see available templates.", answer), Code: "QUICKSTART_TEMPLATE_UNKNOWN"}
}

func parseInitProjectTimestamp(value string) (time.Time, bool) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func selectInitProjectFromList(items []projectSummary) (projectSummary, bool) {
	if len(items) == 0 {
		return projectSummary{}, false
	}
	if item, ok := selectDefaultInitProjectFromList(items); ok {
		return item, true
	}
	selected := items[0]
	selectedCreated, selectedCreatedOK := parseInitProjectTimestamp(selected.CreatedAt)
	selectedUpdated, selectedUpdatedOK := parseInitProjectTimestamp(selected.UpdatedAt)
	for _, item := range items[1:] {
		itemCreated, itemCreatedOK := parseInitProjectTimestamp(item.CreatedAt)
		switch {
		case itemCreatedOK && !selectedCreatedOK:
			selected = item
			selectedCreated = itemCreated
			selectedCreatedOK = true
			selectedUpdated, selectedUpdatedOK = parseInitProjectTimestamp(item.UpdatedAt)
			continue
		case !itemCreatedOK || !selectedCreatedOK:
			continue
		case itemCreated.After(selectedCreated):
			selected = item
			selectedCreated = itemCreated
			selectedUpdated, selectedUpdatedOK = parseInitProjectTimestamp(item.UpdatedAt)
			continue
		case !itemCreated.Equal(selectedCreated):
			continue
		}
		itemUpdated, itemUpdatedOK := parseInitProjectTimestamp(item.UpdatedAt)
		switch {
		case itemUpdatedOK && !selectedUpdatedOK:
			selected = item
			selectedCreated = itemCreated
			selectedUpdated = itemUpdated
			selectedUpdatedOK = true
		case itemUpdatedOK && selectedUpdatedOK && itemUpdated.After(selectedUpdated):
			selected = item
			selectedCreated = itemCreated
			selectedUpdated = itemUpdated
		case itemUpdatedOK == selectedUpdatedOK && item.ProjectID > selected.ProjectID:
			selected = item
			selectedCreated = itemCreated
			selectedUpdated = itemUpdated
			selectedUpdatedOK = itemUpdatedOK
		}
	}
	return selected, true
}

func selectDefaultInitProjectFromList(items []projectSummary) (projectSummary, bool) {
	for _, item := range items {
		if item.Name == "Default Project" {
			return item, true
		}
	}
	return projectSummary{}, false
}

func initProjectChoiceItems(items []projectSummary) []projectSummary {
	choices := append([]projectSummary{}, items...)
	sort.SliceStable(choices, func(i, j int) bool {
		leftCreated, leftCreatedOK := parseInitProjectTimestamp(choices[i].CreatedAt)
		rightCreated, rightCreatedOK := parseInitProjectTimestamp(choices[j].CreatedAt)
		switch {
		case leftCreatedOK && rightCreatedOK && !leftCreated.Equal(rightCreated):
			return leftCreated.Before(rightCreated)
		case leftCreatedOK != rightCreatedOK:
			return !leftCreatedOK
		}
		leftUpdated, leftUpdatedOK := parseInitProjectTimestamp(choices[i].UpdatedAt)
		rightUpdated, rightUpdatedOK := parseInitProjectTimestamp(choices[j].UpdatedAt)
		switch {
		case leftUpdatedOK && rightUpdatedOK && !leftUpdated.Equal(rightUpdated):
			return leftUpdated.Before(rightUpdated)
		case leftUpdatedOK != rightUpdatedOK:
			return !leftUpdatedOK
		}
		return choices[i].ProjectID < choices[j].ProjectID
	})
	return choices
}

// chooseInitProject prompts a human user to either create a fresh project or bind
// the new quickstart to one of the existing projects. The default selection is
// the most recently created project, displayed last.
func chooseInitProject(in io.Reader, out io.Writer, items []projectSummary) (projectSummary, string, error) {
	choices := initProjectChoiceItems(items)
	if len(choices) == 0 {
		return projectSummary{}, "new", nil
	}
	defaultIndex := len(choices) + 1
	reader := bufio.NewReader(in)
	for {
		if _, err := fmt.Fprintln(out, "Choose an Agora project:"); err != nil {
			return projectSummary{}, "", err
		}
		if _, err := fmt.Fprintln(out, "  1. Create a new project"); err != nil {
			return projectSummary{}, "", err
		}
		for index, item := range choices {
			suffix := ""
			if index == len(choices)-1 {
				suffix = " (most recent)"
			}
			if _, err := fmt.Fprintf(out, "  %d. %s (%s)%s\n", index+2, item.Name, item.ProjectID, suffix); err != nil {
				return projectSummary{}, "", err
			}
		}
		if _, err := fmt.Fprintf(out, "Project [%d]: ", defaultIndex); err != nil {
			return projectSummary{}, "", err
		}
		answer, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return projectSummary{}, "", err
		}
		trimmed := strings.ToLower(strings.TrimSpace(answer))
		switch trimmed {
		case "":
			return choices[len(choices)-1], "reuse", nil
		case "1", "new", "c", "create":
			return projectSummary{}, "new", nil
		case "n", "no", "abort", "q", "quit":
			return projectSummary{}, "abort", nil
		}
		if index, parseErr := strconv.Atoi(trimmed); parseErr == nil && index >= 2 && index <= len(choices)+1 {
			return choices[index-2], "reuse", nil
		}
		for _, item := range choices {
			if strings.EqualFold(item.ProjectID, strings.TrimSpace(answer)) || strings.EqualFold(item.Name, strings.TrimSpace(answer)) {
				return item, "reuse", nil
			}
		}
		if _, err := fmt.Fprintf(out, "Please choose 1-%d, enter a project name/id, or type new.\n", len(choices)+1); err != nil {
			return projectSummary{}, "", err
		}
		if errors.Is(err, io.EOF) {
			return projectSummary{}, "abort", nil
		}
	}
}

func (a *App) listInitProjects() (projectContext, []projectSummary, error) {
	ctx, err := loadContext(a.env)
	if err != nil {
		return projectContext{}, nil, err
	}
	list, err := a.listProjects("", 1, 100)
	if err != nil {
		return projectContext{}, nil, err
	}
	return ctx, list.Items, nil
}

func (a *App) resolveInitProject(ctx projectContext, item projectSummary) (projectTarget, error) {
	project, err := a.getProject(item.ProjectID)
	if err != nil {
		return projectTarget{}, err
	}
	return projectTarget{project: project, region: currentRegionFromContext(ctx)}, nil
}

type initProjectResolution struct {
	target                 projectTarget
	projectAction          string
	projectSelectionReason string
	enabledFeatures        []string
	createdRTMDataCenter   string
}

func (a *App) initProject(name, targetDir string, template quickstartTemplate, existingProject string, features []string, rtmDataCenter string, newProject bool, promptForReuse bool, promptOut io.Writer, promptIn io.Reader, progress progressEmitter, op *analyticsOperation, refs ...string) (map[string]any, error) {
	op.source("quickstart", template.ID)
	if !template.Available || !template.SupportsInit {
		return nil, &cliError{Message: fmt.Sprintf("Quickstart template %q is not supported by `agora init`. Use `agora quickstart create` instead.", template.ID), Code: "QUICKSTART_TEMPLATE_UNAVAILABLE"}
	}
	region, err := a.engineRegion()
	if err != nil {
		return nil, err
	}
	refSelection := ""
	if len(refs) > 0 {
		refSelection = refs[0]
	}
	if _, err := a.selectEngine(template, refSelection, region); err != nil {
		return nil, err
	}
	op.beginStage(analyticsStageLocalValidate)
	if len(refs) > 0 {
		if err := validateGitRef(refs[0]); err != nil {
			return nil, &cliError{Code: "QUICKSTART_REF_INVALID", Message: "Invalid quickstart ref."}
		}
	}
	if _, err := resolveScaffoldTarget(targetDir); err != nil {
		return nil, err
	}
	// A code template supplies defaults, not a project preset. Explicit
	// feature choices replace those defaults, as in the legacy init flow.
	if len(features) == 0 {
		features = template.RequiredFeatures
	}
	createFeatures, err := mergeFeatureRequirements(features)
	if err != nil {
		return nil, err
	}
	if template.Scenario == "platform" && (len(features) > 0 || rtmDataCenter != "") {
		return nil, &cliError{Code: "QUICKSTART_SELECTION_MISMATCH", Message: "Platform manages its own services; omit --feature and --rtm-data-center."}
	}
	op.beginStage(analyticsStageProjectResolve)
	resolution, err := a.resolveInitProjectForScaffold(name, createFeatures, existingProject, rtmDataCenter, newProject, promptForReuse, promptOut, promptIn, progress, op, template.Scenario == "platform")
	if err != nil {
		return nil, err
	}
	target := resolution.target

	ref := ""
	if len(refs) > 0 {
		ref = refs[0]
	}
	quickstartResult, err := a.quickstartCreate(template, targetDir, target.project.ProjectID, false, false, promptOut, promptIn, ref, progress, op)
	if err != nil {
		return nil, err
	}
	op.beginStage(analyticsStageContextWrite)
	if err := a.persistInitProjectContext(target); err != nil {
		return nil, err
	}

	result := map[string]any{
		"action":                 "init",
		"enabledFeatures":        resolution.enabledFeatures,
		"envPath":                quickstartResult["envPath"],
		"envStatus":              quickstartResult["envStatus"],
		"metadataPath":           filepath.ToSlash(filepath.Join(localAgoraDirName, localProjectFileName)),
		"nextSteps":              quickstartResult["nextSteps"],
		"path":                   quickstartResult["path"],
		"projectAction":          resolution.projectAction,
		"projectId":              target.project.ProjectID,
		"projectName":            target.project.Name,
		"projectSelectionReason": resolution.projectSelectionReason,
		"region":                 target.region,
		"reusedExistingProject":  resolution.projectAction == "existing",
		"sourceId":               template.ID,
		"sourceType":             "quickstart",
		"status":                 "ready",
		"template":               template.Template,
		"scenario":               template.Scenario,
		"requiredFeatures":       append([]string{}, template.RequiredFeatures...),
		"title":                  template.Title,
	}
	if engine, ok := quickstartResult["engineSelection"]; ok {
		result["engineSelection"] = engine
		result["engineVersion"] = quickstartResult["engineVersion"]
		result["ref"] = quickstartResult["ref"]
	}
	if dependencies, ok := quickstartResult["dependencies"]; ok {
		result["dependencies"] = dependencies
	}
	if quickstartResult["envStatus"] == "credentials-required" {
		result["status"] = "setup-required"
	}
	if packageManager, ok := quickstartResult["packageManager"]; ok {
		result["packageManager"] = packageManager
	}
	if resolution.createdRTMDataCenter != "" {
		result["rtmDataCenter"] = resolution.createdRTMDataCenter
	}
	return result, nil
}

func (a *App) resolveInitProjectForScaffold(name string, createFeatures []string, existingProject string, rtmDataCenter string, newProject bool, promptForReuse bool, promptOut io.Writer, promptIn io.Reader, progress progressEmitter, op *analyticsOperation, platform ...bool) (initProjectResolution, error) {
	var target projectTarget
	projectAction := "existing"
	projectSelectionReason := "explicit_project"
	enabledFeatures := []string{}
	needsCreate := false
	createdRTMDataCenter := ""

	switch {
	case strings.TrimSpace(existingProject) != "":
		resolved, err := a.resolveProjectTarget(existingProject)
		if err != nil {
			return initProjectResolution{}, err
		}
		target = resolved
	case newProject:
		needsCreate = true
		projectSelectionReason = "new_project"
	default:
		ctx, items, err := a.listInitProjects()
		if err != nil {
			return initProjectResolution{}, err
		}
		if len(items) == 0 {
			needsCreate = true
			projectSelectionReason = "no_existing_projects"
			break
		}
		if item, ok := selectDefaultInitProjectFromList(items); ok {
			resolved, err := a.resolveInitProject(ctx, item)
			if err != nil {
				return initProjectResolution{}, err
			}
			target = resolved
			projectSelectionReason = "default_name"
			break
		}
		if promptForReuse {
			selected, action, err := chooseInitProject(promptIn, promptOut, items)
			if err != nil {
				return initProjectResolution{}, err
			}
			switch action {
			case "abort":
				return initProjectResolution{}, &cliError{Message: "init aborted by user.", Code: "INIT_ABORTED"}
			case "new":
				needsCreate = true
				projectSelectionReason = "interactive_new_project"
			default:
				resolved, err := a.resolveInitProject(ctx, selected)
				if err != nil {
					return initProjectResolution{}, err
				}
				target = resolved
				projectSelectionReason = "interactive_selection"
			}
		} else {
			item, ok := selectInitProjectFromList(items)
			if !ok {
				needsCreate = true
				projectSelectionReason = "no_existing_projects"
				break
			}
			resolved, err := a.resolveInitProject(ctx, item)
			if err != nil {
				return initProjectResolution{}, err
			}
			target = resolved
			projectSelectionReason = "most_recent"
		}
	}

	if needsCreate {
		featuresToEnable := createFeatures
		progress.emit("project:create", "Creating Agora project", map[string]any{"projectName": name, "features": featuresToEnable})
		var projectResult map[string]any
		var err error
		if len(platform) > 0 && platform[0] {
			var created projectDetail
			created, err = a.createProject(name, "", op)
			projectResult = map[string]any{"projectId": created.ProjectID, "enabledFeatures": []string{}}
		} else {
			projectResult, err = a.projectCreate(name, "", featuresToEnable, rtmDataCenter, "", op)
		}
		if err != nil {
			return initProjectResolution{}, err
		}
		projectAction = "created"
		if list, ok := projectResult["enabledFeatures"].([]string); ok {
			enabledFeatures = list
		}
		if value, ok := projectResult["rtmDataCenter"]; ok {
			createdRTMDataCenter = asString(value)
		}
		resolved, err := a.resolveProjectTarget(asString(projectResult["projectId"]))
		if err != nil {
			return initProjectResolution{}, err
		}
		target = resolved
		progress.emit("project:created", "Agora project ready", map[string]any{"projectId": target.project.ProjectID, "projectName": target.project.Name})
	} else {
		progress.emit("project:reuse", "Reusing existing Agora project", map[string]any{"projectId": target.project.ProjectID, "projectName": target.project.Name})
	}

	op.setProjectAction(projectAction)
	return initProjectResolution{
		target:                 target,
		projectAction:          projectAction,
		projectSelectionReason: projectSelectionReason,
		enabledFeatures:        enabledFeatures,
		createdRTMDataCenter:   createdRTMDataCenter,
	}, nil
}

func (a *App) persistInitProjectContext(target projectTarget) error {
	ctx, err := loadContext(a.env)
	if err != nil {
		return err
	}
	ctx.CurrentProjectID = &target.project.ProjectID
	ctx.CurrentProjectName = &target.project.Name
	ctx.CurrentRegion = target.region
	if err := saveContext(a.env, ctx); err != nil {
		return err
	}
	return nil
}
