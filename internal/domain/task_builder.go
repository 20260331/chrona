package domain

import (
	"fmt"
	"time"
)

type TaskBuilder struct {
	task Task
	err  error
}

func NewTask(name, kind string) TaskBuilder {
	task := Task{Name: name, Kind: kind, Enabled: true, ConcurrencyPolicy: "allow", TimeoutSeconds: 300, Payload: map[string]any{}, Labels: map[string]string{}, Retry: DefaultRetryPolicy(), Schedule: Schedule{Kind: "once", Timezone: "UTC", MisfirePolicy: "run_once", MaxCatchUpRuns: DefaultMaxCatchUpRuns}}
	return TaskBuilder{task: task}
}
func (b TaskBuilder) Description(value string) TaskBuilder     { b.task.Description = value; return b }
func (b TaskBuilder) Payload(value map[string]any) TaskBuilder { b.task.Payload = value; return b }
func (b TaskBuilder) Capabilities(values ...string) TaskBuilder {
	b.task.RequiredCapabilities = NormalizeCapabilities(values)
	return b
}
func (b TaskBuilder) Labels(values map[string]string) TaskBuilder {
	b.task.Labels = MergeLabels(nil, values)
	return b
}
func (b TaskBuilder) Timeout(value time.Duration) TaskBuilder {
	if value < time.Second || value > 24*time.Hour {
		b.err = fmt.Errorf("timeout outside 1 second to 24 hours")
		return b
	}
	b.task.TimeoutSeconds = int(value.Seconds())
	return b
}
func (b TaskBuilder) Concurrency(policy string) TaskBuilder {
	b.task.ConcurrencyPolicy = policy
	return b
}
func (b TaskBuilder) Once(at time.Time) TaskBuilder {
	b.task.Schedule = Schedule{Kind: "once", At: &at, Timezone: "UTC", MisfirePolicy: "run_once", MaxCatchUpRuns: DefaultMaxCatchUpRuns}
	return b
}
func (b TaskBuilder) Cron(expression, timezone string) TaskBuilder {
	b.task.Schedule = Schedule{Kind: "cron", Expression: expression, Timezone: timezone, MisfirePolicy: "run_once", MaxCatchUpRuns: DefaultMaxCatchUpRuns}
	return b
}
func (b TaskBuilder) Misfire(policy string, max int) TaskBuilder {
	b.task.Schedule.MisfirePolicy = policy
	b.task.Schedule.MaxCatchUpRuns = max
	return b
}
func (b TaskBuilder) Retry(policy RetryPolicy) TaskBuilder { b.task.Retry = policy; return b }
func (b TaskBuilder) Disabled() TaskBuilder                { b.task.Enabled = false; return b }
func (b TaskBuilder) Build(now time.Time) (Task, error) {
	if b.err != nil {
		return Task{}, b.err
	}
	b.task.Normalize()
	if err := b.task.Validate(now); err != nil {
		return Task{}, err
	}
	return b.task, nil
}

func CopyTask(value Task) Task {
	out := value
	out.Payload = copyAnyMap(value.Payload)
	out.Labels = MergeLabels(nil, value.Labels)
	out.RequiredCapabilities = append([]string(nil), value.RequiredCapabilities...)
	if value.Schedule.At != nil {
		at := *value.Schedule.At
		out.Schedule.At = &at
	}
	if value.Schedule.NextRunAt != nil {
		next := *value.Schedule.NextRunAt
		out.Schedule.NextRunAt = &next
	}
	return out
}
func copyAnyMap(value map[string]any) map[string]any {
	out := map[string]any{}
	for key, item := range value {
		switch child := item.(type) {
		case map[string]any:
			out[key] = copyAnyMap(child)
		case []any:
			out[key] = append([]any(nil), child...)
		default:
			out[key] = child
		}
	}
	return out
}
