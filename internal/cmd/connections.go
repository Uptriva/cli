package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

type connection struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"`
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Location    string  `json:"location"`
	TokenPrefix string  `json:"token_prefix"`
	LastSeenAt  *string `json:"last_seen_at"`
}

type connectionListResponse struct {
	Connections []connection `json:"connections"`
	Usage       int          `json:"usage"`
	Limit       int          `json:"limit"`
}

func listConnections(cl interface{ Get(string, any) error }) (*connectionListResponse, error) {
	var resp connectionListResponse
	if err := cl.Get("/connections/", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func resolveConnection(cl interface{ Get(string, any) error }, arg string) (*connection, error) {
	resp, err := listConnections(cl)
	if err != nil {
		return nil, err
	}
	var exact, prefix []connection
	for _, cn := range resp.Connections {
		if strings.EqualFold(cn.Name, arg) || cn.ID == arg {
			exact = append(exact, cn)
			continue
		}
		if strings.HasPrefix(cn.ID, arg) {
			prefix = append(prefix, cn)
		}
	}
	if len(exact) == 1 {
		return &exact[0], nil
	}
	if len(exact) > 1 {
		return nil, fmt.Errorf("multiple connections named %q, use the id", arg)
	}
	if len(prefix) == 1 {
		return &prefix[0], nil
	}
	if len(prefix) > 1 {
		return nil, fmt.Errorf("id prefix %q matches multiple connections", arg)
	}
	return nil, fmt.Errorf("no connection matching %q", arg)
}

func connectionsCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "connections",
		Short: "Manage connection hub integrations (docker, kubernetes, smokeping)",
		RunE: func(c *cobra.Command, args []string) error {
			cl, err := client()
			if err != nil {
				return err
			}
			resp, err := listConnections(cl)
			if err != nil {
				return err
			}
			if outputJSON {
				b, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Print(sanitizeBody(b))
				return nil
			}
			if len(resp.Connections) == 0 {
				fmt.Println("No connections.")
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tTYPE\tNAME\tSTATUS\tLAST SEEN")
			for _, cn := range resp.Connections {
				id := cn.ID
				if len(id) > 8 {
					id = id[:8]
				}
				seen := "-"
				if cn.LastSeenAt != nil {
					if ts, err := time.Parse(time.RFC3339, *cn.LastSeenAt); err == nil {
						seen = time.Since(ts).Round(time.Minute).String() + " ago"
					}
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", id, safe(cn.Type), safe(cn.Name), safe(cn.Status), safe(seen))
			}
			w.Flush()
			if resp.Limit > 0 {
				fmt.Printf("\n%d / %d connections used\n", resp.Usage, resp.Limit)
			}
			return nil
		},
	}

	show := &cobra.Command{
		Use:   "show <id|name>",
		Short: "Connection details",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cl, err := client()
			if err != nil {
				return err
			}
			cn, err := resolveConnection(cl, args[0])
			if err != nil {
				return err
			}
			var raw any
			if err := cl.Get("/connections/"+url.PathEscape(cn.ID)+"/capabilities", &raw); err != nil {
				return err
			}
			b, _ := json.MarshalIndent(raw, "", "  ")
			fmt.Print(sanitizeBody(b))
			return nil
		},
	}

	del := &cobra.Command{
		Use:   "delete <id|name>",
		Short: "Delete a connection and revoke its ingest tokens",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cl, err := client()
			if err != nil {
				return err
			}
			cn, err := resolveConnection(cl, args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Deleting connection %q (%s, type %s)\n", safe(cn.Name), cn.ID, safe(cn.Type))
			return cl.Delete("/connections/" + url.PathEscape(cn.ID))
		},
	}

	events := observabilitySubcmd("events", "Recent connection events (lifecycle, warnings)", "/observability/events")
	logs := observabilitySubcmd("logs", "Connection observability logs", "/observability/logs")
	dstats := observabilitySubcmd("docker-stats", "Per-container docker resource stats", "/observability/docker-stats")
	kube := observabilitySubcmd("kube-metrics", "Kubernetes pod metrics", "/observability/kube-metrics")

	c.AddCommand(show, del, events, logs, dstats, kube)
	return c
}

var obsHours int

func observabilitySubcmd(use, short, suffix string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use + " <id|name>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			cl, err := client()
			if err != nil {
				return err
			}
			cn, err := resolveConnection(cl, args[0])
			if err != nil {
				return err
			}
			path := "/connections/" + url.PathEscape(cn.ID) + suffix
			if obsHours > 0 {
				path += fmt.Sprintf("?hours=%d", obsHours)
			}
			var raw any
			if err := cl.Get(path, &raw); err != nil {
				return err
			}
			b, _ := json.MarshalIndent(raw, "", "  ")
			fmt.Print(sanitizeBody(b))
			return nil
		},
	}
	cmd.Flags().IntVar(&obsHours, "hours", 0, "lookback window in hours")
	return cmd
}
