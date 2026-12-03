package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ngicks/cmdman/cmdmanlib/cmdman/logdriver"
	"github.com/ngicks/cmdman/cmdmanlib/cmdman/model"
	"github.com/ngicks/go-common/contextkey"
)

// Labels of intermediate commands: the cmdman commands a command's lifecycle
// hooks create besides the command itself. An exec command runs one hook event
// and is named by [ExecCommandName]; a resource holder stores one resource
// value, is never started, and is named by [HolderName]. Every intermediate
// also carries the [model.LifecycleContext] labels of its owner.
const (
	// LabelPrefix starts every label this package sets.
	LabelPrefix = "cmdman.lifecycle."
	// LabelIntermediate is [IntermediateExec] or [IntermediateHolder].
	LabelIntermediate = LabelPrefix + "intermediate"
	// LabelOwner is [Owner.Name] of the command the intermediate was created
	// for.
	LabelOwner = LabelPrefix + "owner"
	// LabelHook is the name of the hook an exec command runs.
	LabelHook = LabelPrefix + "hook"
	// LabelHookEvent is the [model.LifecycleEvent] an exec command runs.
	LabelHookEvent = LabelPrefix + "hook-event"
	// LabelResourceKey is the resource key a holder stores the value of.
	LabelResourceKey = LabelPrefix + "resource.key"
	// LabelResourceValue is the stored resource value.
	LabelResourceValue = LabelPrefix + "resource.value"
	// LabelResourceRelease is the hook event that releases the resource, as a
	// JSON object {"event", "args", "on_error"}. It is absent when nothing
	// releases the resource.
	LabelResourceRelease = LabelPrefix + "resource.release"
	// LabelEnvAliases is the [model.LifecycleContext.EnvAliases] of the owner
	// as a JSON object, kept so a release runs with them once the owner is
	// gone. It is absent when there are none.
	LabelEnvAliases = LabelPrefix + "env-aliases"
)

// Values of [LabelIntermediate].
const (
	IntermediateExec   = "exec"
	IntermediateHolder = "holder"
)

// ExecCommandName returns the cmdman command name under which hook runs ev for
// the command owner: "<owner>.hook.<hook>.<event>".
func ExecCommandName(owner, hook string, ev model.LifecycleEvent) string {
	return owner + ".hook." + hook + "." + string(ev)
}

// HolderName returns the cmdman command name that holds the resource key for
// the command owner: "<owner>.res.<key>".
func HolderName(owner, key string) string {
	return owner + ".res." + key
}

// HolderSelector returns the labels that find the holder of the resource key
// of the command owner.
func HolderSelector(owner, key string) map[string]string {
	return map[string]string{
		LabelIntermediate: IntermediateHolder,
		LabelOwner:        owner,
		LabelResourceKey:  key,
	}
}

// execLabels returns the labels of the exec command that runs hook's ev for
// owner, whose lifecycle context labels are ctxLabels.
func execLabels(owner string, ctxLabels map[string]string, hook string,
	ev model.LifecycleEvent,
) map[string]string {
	labels := maps.Clone(ctxLabels)
	if labels == nil {
		labels = make(map[string]string, 4)
	}
	maps.Copy(labels, execSelector(owner, hook, ev))
	return labels
}

// execSelector returns the labels that select the exec commands of hook's ev
// for owner, those an earlier run of the same event left included. The
// context labels are left out, so a change of them does not hide an earlier
// run.
func execSelector(owner, hook string, ev model.LifecycleEvent) map[string]string {
	return map[string]string{
		LabelIntermediate: IntermediateExec,
		LabelOwner:        owner,
		LabelHook:         hook,
		LabelHookEvent:    string(ev),
	}
}

// Release is the event that releases a resource, as a holder stores it.
type Release struct {
	Event   model.LifecycleEvent `json:"event"`
	Args    []string             `json:"args"`
	OnError model.OnError        `json:"on_error"`
}

// Holder is the content of one resource holder.
type Holder struct {
	// Owner is [Owner.Name] of the command the resource is held for.
	Owner string
	Key   string
	Value string
	// Release is nil when nothing releases the resource.
	Release *Release
	// Dir and Env are what the release hook runs with.
	Dir string
	Env []string
	// Context is the lifecycle context of the owner. Its labels are set on the
	// holder and on the exec command of the release.
	Context model.LifecycleContext
}

// Name returns the cmdman command name of h.
func (h Holder) Name() string {
	return HolderName(h.Owner, h.Key)
}

// EnvValue returns the value Env sets for key, the last one when it sets more.
func (h Holder) EnvValue(key string) (string, bool) {
	for _, kv := range slices.Backward(h.Env) {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v, true
		}
	}
	return "", false
}

// HookName returns the name of the hook that acquired the resource. The
// environment kept for the release hook names it; the resource key stands in
// for a holder whose environment does not.
func (h Holder) HookName() string {
	if name, ok := h.EnvValue(ENV_CMDMAN_LIFECYCLE_HOOK_NAME); ok && name != "" {
		return name
	}
	return h.Key
}

// ReleasedAtStop reports whether h stores a stop_pre or stop_post release, the
// release of a resource a start acquired. Only a stop of the owner runs it.
func (h Holder) ReleasedAtStop() bool {
	return h.Release != nil && h.Release.Event.IsStop()
}

func (h Holder) labels() (map[string]string, error) {
	labels := maps.Clone(h.Context.Labels)
	if labels == nil {
		labels = make(map[string]string, 6)
	}
	maps.Copy(labels, HolderSelector(h.Owner, h.Key))
	labels[LabelResourceValue] = h.Value
	if h.Release != nil {
		release, err := json.Marshal(h.Release)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", LabelResourceRelease, err)
		}
		labels[LabelResourceRelease] = string(release)
	}
	if len(h.Context.EnvAliases) > 0 {
		aliases, err := json.Marshal(h.Context.EnvAliases)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", LabelEnvAliases, err)
		}
		labels[LabelEnvAliases] = string(aliases)
	}
	return labels, nil
}

// DecodeHolder reads a holder back from its stored entry.
func DecodeHolder(e Entry) (Holder, error) {
	if e.Labels[LabelIntermediate] != IntermediateHolder {
		return Holder{}, fmt.Errorf("command %q is no resource holder", e.Name)
	}
	h := Holder{
		Owner: e.Labels[LabelOwner],
		Key:   e.Labels[LabelResourceKey],
		Value: e.Labels[LabelResourceValue],
		Dir:   e.Dir,
		Env:   slices.Clone(e.Env),
	}
	if raw := e.Labels[LabelResourceRelease]; raw != "" {
		var release Release
		if err := json.Unmarshal([]byte(raw), &release); err != nil {
			return Holder{}, fmt.Errorf(
				"resource holder %q: decode %s: %w", e.Name, LabelResourceRelease, err)
		}
		h.Release = &release
	}
	if raw := e.Labels[LabelEnvAliases]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &h.Context.EnvAliases); err != nil {
			return Holder{}, fmt.Errorf(
				"resource holder %q: decode %s: %w", e.Name, LabelEnvAliases, err)
		}
	}
	for k, v := range e.Labels {
		if strings.HasPrefix(k, LabelPrefix) {
			continue
		}
		if h.Context.Labels == nil {
			h.Context.Labels = make(map[string]string)
		}
		h.Context.Labels[k] = v
	}
	return h, nil
}

// FindHolder returns the stored holder of the resource key of owner, or nil
// when there is none.
func (r *Runner) FindHolder(ctx context.Context, owner, key string) (*Entry, error) {
	entries, err := r.backend.FindCommands(ctx, HolderSelector(owner, key))
	if err != nil {
		return nil, fmt.Errorf("look up holder of resource %q: %w", key, err)
	}
	switch len(entries) {
	case 0:
		return nil, nil
	case 1:
		return &entries[0], nil
	default:
		return nil, fmt.Errorf(
			"resource %q of %s has %d holders", key, owner, len(entries))
	}
}

// PutHolder creates h, or replaces the holder that already has its name. A
// failed replacement leaves the previous holder in place.
func (r *Runner) PutHolder(ctx context.Context, h Holder) error {
	labels, err := h.labels()
	if err != nil {
		return err
	}
	// The holder is never started. Env is the release hook's environment, kept
	// as given so that it reaches the exec command which eventually runs the
	// release; that command gets its own cmdman context variables.
	_, err = r.backend.CreateCommand(ctx, CommandSpec{
		Name:      h.Name(),
		Dir:       h.Dir,
		Env:       h.Env,
		InjectEnv: false,
		Argv:      []string{"true"},
		LogDriver: logdriver.DriverNone,
		Labels:    labels,
		Replace:   true,
	})
	if err != nil {
		return fmt.Errorf("store resource %q in %s: %w", h.Key, h.Name(), err)
	}
	return nil
}

// DropHolder removes the holder of the resource key of owner, if there is one.
func (r *Runner) DropHolder(ctx context.Context, owner, key string) error {
	holder, err := r.FindHolder(ctx, owner, key)
	if err != nil || holder == nil {
		return err
	}
	if err := r.backend.RemoveCommand(ctx, holder.ID); err != nil {
		return fmt.Errorf("remove holder %s of resource %q: %w", holder.Name, key, err)
	}
	return nil
}

// releaseStopResources runs the stored stop_pre or stop_post release of every
// resource held for the owner of c, as [call.runRelease] runs it under the
// on_error stored with it. Every release is tried, and their failures are
// returned. A release that fails keeps its value for a later remove. A holder
// that cannot be read is left alone with a warning.
func (c *call) releaseStopResources(ctx context.Context) error {
	logger := contextkey.ValueSlogLoggerDefault(ctx)
	entries, err := c.r.backend.FindCommands(ctx, map[string]string{
		LabelIntermediate: IntermediateHolder,
		LabelOwner:        c.owner.Name,
	})
	if err != nil {
		return fmt.Errorf("look up resource holders of %s: %w", c.owner.Name, err)
	}
	var errs []error
	for _, e := range entries {
		h, err := DecodeHolder(e)
		if err != nil {
			logger.WarnContext(ctx, "lifecycle: skip unreadable resource holder",
				"holder", e.Name, "error", err)
			continue
		}
		if !h.ReleasedAtStop() {
			continue
		}
		if _, err := c.runRelease(ctx, h); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// removeLeftExecs removes the exec commands of the owner of c that are not
// running. A failure is logged, not returned: it leaves a record for
// inspection behind and touches nothing of the owner.
func (c *call) removeLeftExecs(ctx context.Context) {
	logger := contextkey.ValueSlogLoggerDefault(ctx)
	entries, err := c.r.backend.FindCommands(ctx, map[string]string{
		LabelIntermediate: IntermediateExec,
		LabelOwner:        c.owner.Name,
	})
	if err != nil {
		logger.WarnContext(ctx, "lifecycle: look up hook commands left by failed hooks",
			"command", c.owner.Name, "error", err)
		return
	}
	for _, e := range entries {
		if e.live() {
			continue
		}
		if err := c.r.backend.RemoveCommand(ctx, e.ID); err != nil {
			logger.WarnContext(ctx, "lifecycle: remove hook command left by a failed hook",
				"command", e.Name, "error", err)
		}
	}
}

// clearStaleExecs stops and removes the exec commands an earlier run of the
// same hook event left, as selected by labels, so the name is free again and no
// earlier run is still going when the next one starts. Only a starting or
// running one is stopped: one that never started, such as the exec command of
// a run that died between its create and its start, has no monitor a stop could
// reach.
func (r *Runner) clearStaleExecs(ctx context.Context, labels map[string]string) error {
	entries, err := r.backend.FindCommands(ctx, labels)
	if err != nil {
		return fmt.Errorf("look up earlier hook commands: %w", err)
	}
	for _, e := range entries {
		if e.live() {
			if err := r.backend.StopCommand(ctx, e.ID); err != nil {
				return fmt.Errorf("stop earlier hook command %s: %w", e.Name, err)
			}
		}
		if err := r.backend.RemoveCommand(ctx, e.ID); err != nil {
			return fmt.Errorf("remove earlier hook command %s: %w", e.Name, err)
		}
	}
	return nil
}
