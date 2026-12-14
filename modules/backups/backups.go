// Package backups is the Backups module: each backup CronJob in the cluster with when it last
// succeeded, whether its last run failed, and whether it's overdue, with run now. It reaches the
// cluster through the Kubernetes module's connection.
package backups

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/kube"
	"rackhand/live"
	"rackhand/modules/kubernetes"
	"rackhand/tools"
)

const ID = "backups"

const (
	defaultSelector = "app.kubernetes.io/name=backup"
	defaultMaxAge   = 26
)

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "Backups", Icon: "archive",
		Description: "Backup CronJobs in Kubernetes: when each last succeeded, failures, and overdue jobs, with run now.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "selector", Label: "Label selector", Placeholder: defaultSelector, Help: "Which CronJobs are backups. Leave blank for " + defaultSelector + "."},
		{Key: "tag_label", Label: "Name label", Placeholder: "example.com/backup-tag", Help: "A label that gives each backup a short name. Leave blank to use the CronJob's name."},
		{Key: "max_age_hours", Label: "Overdue after (hours)", Kind: "number", Placeholder: strconv.Itoa(defaultMaxAge), Help: "A backup that hasn't succeeded for this long shows on Home."},
	}
}

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "Backups", Href: "/backups", Icon: "archive"}}
}

func (*Module) Test(ctx context.Context, settings core.Settings) error {
	if !core.Enabled(ctx, kubernetes.ID) {
		return &actions.Problem{Message: "Turn on the Kubernetes module first; Backups reads the cluster through it."}
	}
	if _, err := maxAge(settings); err != nil {
		return err
	}
	c, err := kubernetes.Client(ctx)
	if err != nil {
		return err
	}

	return c.Get(ctx, "/apis/batch/v1/cronjobs?limit=1&labelSelector="+url.QueryEscape(selector(settings)), nil)
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/backups", Index)
			route.Post("/backups/runs", RunStore).Middleware(middleware.ThrottlePerMinute(10).WithBucket("backup-runs"))
		})
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

// Notices puts a backup whose last run failed, or one that's overdue, on Home.
func (*Module) Notices(ctx context.Context) []core.Notice {
	list, err := Load(ctx)
	if err != nil {
		return []core.Notice{{Module: ID, Level: "warning", Title: "Rackhand can't read the backup jobs", Detail: err.Error(), Href: "/backups"}}
	}
	notices := []core.Notice{}
	for _, b := range list.Backups {
		switch {
		case b.LastResult == "failed":
			notices = append(notices, core.Notice{Module: ID, Level: "critical", Title: "Backup " + b.Tag + " failed", Detail: "Its last run in " + b.Namespace + " didn't finish.", Href: "/backups"})
		case b.Overdue:
			notices = append(notices, core.Notice{Module: ID, Level: "warning", Title: "Backup " + b.Tag + " is overdue", Detail: fmt.Sprintf("Nothing has succeeded for over %d hours.", list.MaxAgeHours), Href: "/backups"})
		}
	}

	return notices
}

func selector(settings core.Settings) string {
	if s := strings.TrimSpace(settings["selector"]); s != "" {
		return s
	}
	return defaultSelector
}

func maxAge(settings core.Settings) (int, error) {
	raw := strings.TrimSpace(settings["max_age_hours"])
	if raw == "" {
		return defaultMaxAge, nil
	}
	hours, err := strconv.Atoi(raw)
	if err != nil || hours < 1 || hours > 24*90 {
		return 0, &actions.Problem{Field: "max_age_hours", Message: "Enter a number of hours from 1 to 2160."}
	}
	return hours, nil
}

// Backup is one backup CronJob. LastResult is "succeeded", "failed", "running", or "" before its
// first run.
type Backup struct {
	Namespace   string     `json:"namespace"`
	Name        string     `json:"name"`
	Tag         string     `json:"tag"`
	Schedule    string     `json:"schedule"`
	Suspended   bool       `json:"suspended"`
	LastSuccess *time.Time `json:"last_success"`
	LastRun     *time.Time `json:"last_run"`
	LastResult  string     `json:"last_result"`
	Overdue     bool       `json:"overdue"`
}

type List struct {
	Selector    string   `json:"selector"`
	MaxAgeHours int      `json:"max_age_hours"`
	Backups     []Backup `json:"backups"`
}

type cronJob struct {
	Metadata kube.Meta `json:"metadata"`
	Spec     struct {
		Schedule    string          `json:"schedule"`
		Suspend     bool            `json:"suspend"`
		JobTemplate json.RawMessage `json:"jobTemplate"`
	} `json:"spec"`
	Status struct {
		LastScheduleTime   *time.Time `json:"lastScheduleTime"`
		LastSuccessfulTime *time.Time `json:"lastSuccessfulTime"`
	} `json:"status"`
}

type job struct {
	Metadata kube.Meta `json:"metadata"`
	Status   struct {
		Active         int              `json:"active"`
		Conditions     []kube.Condition `json:"conditions"`
		CompletionTime *time.Time       `json:"completionTime"`
	} `json:"status"`
}

func (j job) result() string {
	if c, ok := kube.Find(j.Status.Conditions, "Complete"); ok && c.Status == "True" {
		return "succeeded"
	}
	if c, ok := kube.Find(j.Status.Conditions, "Failed"); ok && c.Status == "True" {
		return "failed"
	}
	return "running"
}

// Load reads the backup CronJobs and their latest Jobs.
func Load(ctx context.Context) (List, error) {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return List{}, err
	}
	hours, err := maxAge(settings)
	if err != nil {
		return List{}, err
	}
	if !core.Enabled(ctx, kubernetes.ID) {
		return List{}, errors.New("the Kubernetes module is off")
	}
	c, err := kubernetes.Client(ctx)
	if err != nil {
		return List{}, err
	}
	list := List{Selector: selector(settings), MaxAgeHours: hours, Backups: []Backup{}}
	tagLabel := strings.TrimSpace(settings["tag_label"])

	var crons kube.List[cronJob]
	if err := c.Get(ctx, "/apis/batch/v1/cronjobs?labelSelector="+url.QueryEscape(list.Selector), &crons); err != nil {
		return List{}, err
	}
	var jobs kube.List[job]
	if len(crons.Items) > 0 {
		if err := c.Get(ctx, "/apis/batch/v1/jobs", &jobs); err != nil {
			return List{}, err
		}
	}
	latest := map[string]job{}
	for _, j := range jobs.Items {
		for _, owner := range j.Metadata.OwnerReferences {
			if owner.Kind == "CronJob" {
				if seen, ok := latest[owner.UID]; !ok || j.Metadata.CreationTimestamp.After(seen.Metadata.CreationTimestamp) {
					latest[owner.UID] = j
				}
			}
		}
	}

	now := date.Now(ctx)
	limit := time.Duration(hours) * time.Hour
	for _, cron := range crons.Items {
		b := Backup{
			Namespace: cron.Metadata.Namespace, Name: cron.Metadata.Name, Schedule: cron.Spec.Schedule, Suspended: cron.Spec.Suspend,
			LastSuccess: cron.Status.LastSuccessfulTime, LastRun: cron.Status.LastScheduleTime,
		}
		if tagLabel != "" {
			b.Tag = cron.Metadata.Labels[tagLabel]
		}
		if b.Tag == "" {
			b.Tag = cron.Metadata.Name
		}
		if j, ok := latest[cron.Metadata.UID]; ok {
			b.LastResult = j.result()
			created := j.Metadata.CreationTimestamp
			if b.LastRun == nil || created.After(*b.LastRun) {
				b.LastRun = &created
			}
			if b.LastResult == "succeeded" && j.Status.CompletionTime != nil && (b.LastSuccess == nil || j.Status.CompletionTime.After(*b.LastSuccess)) {
				b.LastSuccess = j.Status.CompletionTime
			}
		}
		since := cron.Metadata.CreationTimestamp
		if b.LastSuccess != nil {
			since = *b.LastSuccess
		}
		b.Overdue = !b.Suspended && b.LastResult != "running" && now.Sub(since) > limit
		list.Backups = append(list.Backups, b)
	}
	slices.SortFunc(list.Backups, func(a, b Backup) int { return strings.Compare(a.Tag, b.Tag) })

	return list, nil
}

// Run starts a backup now, as kubectl create job --from=cronjob does.
func Run(ctx context.Context, namespace, name string) (string, error) {
	list, err := Load(ctx)
	if err != nil {
		return "", &actions.Problem{Field: "backups", Message: "Rackhand can't read the backup jobs: " + err.Error() + "."}
	}
	if !slices.ContainsFunc(list.Backups, func(b Backup) bool { return b.Namespace == namespace && b.Name == name }) {
		return "", &actions.Problem{Field: "name", Message: "There's no backup job " + namespace + "/" + name + "."}
	}
	c, err := kubernetes.Client(ctx)
	if err != nil {
		return "", err
	}
	var cron cronJob
	if err := c.Get(ctx, "/apis/batch/v1/namespaces/"+namespace+"/cronjobs/"+name, &cron); err != nil {
		return "", &actions.Problem{Field: "backups", Message: "Kubernetes didn't find it: " + err.Error() + "."}
	}
	if b, _ := json.Marshal(cron.Spec.JobTemplate); len(b) == 0 || string(b) == "null" {
		return "", &actions.Problem{Field: "name", Message: name + " has no job template."}
	}
	var template struct {
		Metadata struct {
			Labels      map[string]string `json:"labels"`
			Annotations map[string]string `json:"annotations"`
		} `json:"metadata"`
		Spec json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(cron.Spec.JobTemplate, &template); err != nil {
		return "", err
	}
	annotations := map[string]string{"cronjob.kubernetes.io/instantiate": "manual"}
	for k, v := range template.Metadata.Annotations {
		annotations[k] = v
	}
	jobName := fmt.Sprintf("%s-manual-%d", name, date.Now(ctx).Unix())
	if len(jobName) > 63 {
		jobName = strings.TrimRight(jobName[len(jobName)-63:], "-")
	}
	object := map[string]any{
		"apiVersion": "batch/v1", "kind": "Job",
		"metadata": map[string]any{
			"name": jobName, "namespace": namespace, "labels": template.Metadata.Labels, "annotations": annotations,
			"ownerReferences": []map[string]any{{"apiVersion": "batch/v1", "kind": "CronJob", "name": name, "uid": cron.Metadata.UID, "controller": true}},
		},
		"spec": template.Spec,
	}
	if err := c.Create(ctx, "/apis/batch/v1/namespaces/"+namespace+"/jobs", object, nil); err != nil {
		return "", &actions.Problem{Field: "backups", Message: "Kubernetes didn't start it: " + err.Error() + "."}
	}
	actions.Audit(ctx, "backups.run", namespace+"/"+name, map[string]any{"job": jobName})
	live.Changed(ctx, "started backup "+name)

	return jobName, nil
}
