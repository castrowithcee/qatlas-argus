package doctor

import (
	"fmt"
	"maps"
)

// MessageID names a text of the checks; a surface translates it through Options.Text. The format verbs of a
// translation are those of the English text, in the same order.
type MessageID string

// The texts of the checks.
const (
	AreaMachine  MessageID = "area.machine"
	AreaService  MessageID = "area.service"
	AreaProjects MessageID = "area.projects"

	TitleGit           MessageID = "title.git"
	TitleDataDir       MessageID = "title.datadir"
	TitleDisk          MessageID = "title.disk"
	TitleState         MessageID = "title.state"
	TitleJust          MessageID = "title.just"
	TitleMake          MessageID = "title.make"
	TitleBudget        MessageID = "title.budget"
	TitleUserManager   MessageID = "title.usermanager"
	TitleService       MessageID = "title.service"
	TitleLinger        MessageID = "title.linger"
	TitleContainer     MessageID = "title.container"
	TitleRemote        MessageID = "title.remote"
	TitleStatusCommand MessageID = "title.statuscommand"
	TitleRecipes       MessageID = "title.recipes"

	CauseNotFound        MessageID = "cause.notfound"
	NextInstall          MessageID = "next.install"
	NextInstallByHand    MessageID = "next.install.byhand"
	NextInstallOffer     MessageID = "next.install.offer"
	CauseNewPath         MessageID = "cause.newpath"
	NextNewPath          MessageID = "next.newpath"
	CauseRunnerNeeded    MessageID = "cause.runner.needed"
	CauseRunnerOptional  MessageID = "cause.runner.optional"
	CauseDataDirNotDir   MessageID = "cause.datadir.notdir"
	CauseDataDirReadOnly MessageID = "cause.datadir.readonly"
	CauseDataDirAbsent   MessageID = "cause.datadir.absent"
	NextDataDir          MessageID = "next.datadir"
	CauseDisk            MessageID = "cause.disk"
	NextDisk             MessageID = "next.disk"
	CauseStateSchema     MessageID = "cause.state.schema"
	NextStateSchema      MessageID = "next.state.schema"
	CauseStateUnreadable MessageID = "cause.state.unreadable"
	NextState            MessageID = "next.state"

	CauseBudgetRuns     MessageID = "cause.budget.runs"
	CauseBudgetCPU      MessageID = "cause.budget.cpu"
	CauseBudgetMemory   MessageID = "cause.budget.memory"
	CauseBudgetNoLimits MessageID = "cause.budget.nolimits"
	NextBudget          MessageID = "next.budget"

	ReasonNotLinux     MessageID = "reason.notlinux"
	CauseNoUserManager MessageID = "cause.usermanager"
	NextUserManager    MessageID = "next.usermanager"
	CauseNotInstalled  MessageID = "cause.service.notinstalled"
	NextInstallService MessageID = "next.service.install"
	CauseServiceUnit   MessageID = "cause.service.unit"
	CauseNoLinger      MessageID = "cause.linger"
	NextLinger         MessageID = "next.linger"
	NextLingerOffer    MessageID = "next.linger.offer"
	ReasonNoLoginctl   MessageID = "reason.linger.nologinctl"

	RepairInstall    MessageID = "repair.install"
	RepairLinger     MessageID = "repair.linger"
	StepIfRefused    MessageID = "repair.step.ifrefused"
	RepairNotCarried MessageID = "repair.notcarried"
	RepairFailed     MessageID = "repair.failed"

	CauseNoContainer    MessageID = "cause.container.none"
	NextNoContainer     MessageID = "next.container.none"
	CauseRootful        MessageID = "cause.container.rootful"
	NextRootful         MessageID = "next.container.rootful"
	CauseContainerVM    MessageID = "cause.container.vm"
	ReasonContainerDown MessageID = "reason.container.down"

	NoProjectsRemote MessageID = "none.remote"
	NoProjectsStatus MessageID = "none.status"
	NoProjectsWatch  MessageID = "none.watch"
	SubjectProject   MessageID = "subject.project"
	SubjectRecipe    MessageID = "subject.recipe"
	CauseProjectGone MessageID = "cause.project.gone"
	NextProjectGone  MessageID = "next.project.gone"
	CauseRemote      MessageID = "cause.remote"
	NextRemote       MessageID = "next.remote"
	CauseStatus      MessageID = "cause.status"
	NextStatus       MessageID = "next.status"
	CauseNoRecipe    MessageID = "cause.recipe"
	NextNoRecipe     MessageID = "next.recipe"
	ReasonRecipes    MessageID = "reason.recipes"
)

var english = map[MessageID]string{
	AreaMachine: "machine", AreaService: "service", AreaProjects: "projects",

	TitleGit: "git", TitleDataDir: "data directory", TitleDisk: "free disk space", TitleState: "database",
	TitleJust: "just", TitleMake: "make", TitleBudget: "budget", TitleUserManager: "user manager of systemd",
	TitleService: "user service", TitleLinger: "lingering", TitleContainer: "container runtime",
	TitleRemote: "remotes", TitleStatusCommand: "status commands", TitleRecipes: "recipes of watch rules",

	CauseNotFound:        "%s is not on the search path",
	NextInstall:          "Install %s and make sure it is on PATH.",
	NextInstallByHand:    "Install %s by hand and make sure it is on PATH: %s",
	NextInstallOffer:     "Let `qargus doctor` install %s, which asks first, or install it by hand: %s",
	CauseNewPath:         "it was installed just now, but this process still has the old search path",
	NextNewPath:          "Open a new terminal and run `qargus doctor` again there.",
	CauseRunnerNeeded:    "the project has a file for %s, which is not on the search path",
	CauseRunnerOptional:  "%s is not on the search path; no project needs it",
	CauseDataDirNotDir:   "it is not a directory",
	CauseDataDirReadOnly: "it is not writable: %s",
	CauseDataDirAbsent:   "it does not exist yet; the first command that needs it creates it",
	NextDataDir:          "Give your user write access, or point QARGUS_DATA_DIR at a writable directory.",
	CauseDisk:            "only %d MiB are free, less than %d MiB",
	NextDisk:             "Free some space, for example with `qargus retention prune`.",
	CauseStateSchema:     "%s",
	NextStateSchema:      "Run `qargus project list` with the newest qargus to update the database.",
	CauseStateUnreadable: "it is not readable: %s",
	NextState:            "Check the file in the data directory; a backup of it lies in its folder backups.",

	CauseBudgetRuns:     "%d runs at the same time on %d cores",
	CauseBudgetCPU:      "%d runs with %d%% of a core each need more than the %d cores",
	CauseBudgetMemory:   "%d runs with %d MiB each need more than the %d MiB of memory",
	CauseBudgetNoLimits: "the CPU and memory limits are set but this system cannot enforce them",
	NextBudget:          "Change it with `qargus test budget set`.",

	ReasonNotLinux:     "the service runs on Linux only",
	CauseNoUserManager: "no systemd user manager is reachable, so the limits of CPU and memory do not apply and the service cannot be set up",
	NextUserManager:    "Log in as this user, not through su or sudo, on a system with systemd.",
	CauseNotInstalled:  "the service is not set up to start at login",
	NextInstallService: "Run `qargus service install`, or `qargus serve` in a terminal when needed.",
	CauseServiceUnit:   "its state is not readable: %s",
	CauseNoLinger:      "the service stops after the last logout",
	NextLinger:         "Run `loginctl enable-linger` once.",
	NextLingerOffer:    "Let `qargus doctor` turn it on, which asks first, or run `loginctl enable-linger` once.",
	ReasonNoLoginctl:   "loginctl is not available",

	RepairInstall:    "install %s with %s",
	RepairLinger:     "turn on lingering for your user, which affects all your user services",
	StepIfRefused:    "only if the system refuses that: %s",
	RepairNotCarried: "the package manager does not carry %s; install it by hand: %s",
	RepairFailed:     "%s; run it yourself in a terminal: `%s`",

	CauseNoContainer:    "neither docker nor podman is installed; qargus needs neither",
	NextNoContainer:     "Install one only if your recipes need containers.",
	CauseRootful:        "it runs with root, so its group or user has practically root rights",
	NextRootful:         "Consider the rootless mode of the runtime.",
	CauseContainerVM:    "it runs in a virtual machine on this system",
	ReasonContainerDown: "the runtime does not answer",

	NoProjectsRemote: "no project has a remote",
	NoProjectsStatus: "no project has a status command",
	NoProjectsWatch:  "no project watches its remote",
	SubjectProject:   "%s",
	SubjectRecipe:    "%s: recipe %s",
	CauseProjectGone: "the directory %s of the project is missing",
	NextProjectGone:  "Restore the directory, or remove the project with `qargus project remove`.",
	CauseRemote:      "%s",
	NextRemote:       "Check the address with `git ls-remote`; a private repository needs a Git access (`qargus git-access add`) or, over SSH, a key without a passphrase. With the token in the vault, unlock it (`qargus vault unlock`).",
	CauseStatus:      "the status command %s is missing or not executable",
	NextStatus:       "Set a program that exists with `qargus project set --status-command`, or make it executable.",
	CauseNoRecipe:    "the project directory has no recipe %s for the watch rule",
	NextNoRecipe:     "Add the recipe, or change the rule with `qargus project set`.",
	ReasonRecipes:    "the recipes of %s cannot be read",
}

// English returns the English texts, so that a surface can check that its translation is complete.
func English() map[MessageID]string { return maps.Clone(english) }

func (c *checker) msg(id MessageID, args ...any) string {
	if len(args) == 0 {
		return c.text(id)
	}
	return fmt.Sprintf(c.text(id), args...)
}
