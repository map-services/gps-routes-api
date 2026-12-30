package cmds

import (
	"fmt"
	"math"
	"strconv"

	"github.com/earthboundkid/versioninfo/v2"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:  "gps-routes",
		Long: `HTTP server, DB migration and data import/export`,
	}

	var importCmd = &cobra.Command{
		Use:   "import [path]",
		Short: "Import JSON route data from specified path into SQLite",
		Long:  "Imports route metadata from JSON backup files at path into the SQLite database at SQLITE_DB_PATH (default data/routes.db).\nThe schema is (re)created from db/migrations/00002_sqlite_schema.sql before import. Import only writes rows; bbox + haversine queries work via the built-in R*Tree + haversine_distance function (no Spatialite required).",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			overwrite, _ := cmd.Flags().GetBool("overwrite")
			ImportData(args[0], math.MaxInt64, overwrite)
		},
	}

	var apiServerCmd = &cobra.Command{
		Use:   "api-server [port]",
		Short: "Start HTTP API server",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			port, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid port number: %w", err)
			}
			NewHttpApiServer(port)
			return nil
		},
	}

	var sitemapCmd = &cobra.Command{
		Use:   "sitemap [base_host_url]",
		Short: "Generate sitemap.xml",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			GenerateSitemap(args[0])
		},
	}

	var versionCmd = &cobra.Command{
		Use:   "version",
		Short: "Show version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(versioninfo.Short())
		},
	}

	var healthcheckCmd = &cobra.Command{
		Use:   "healthcheck [listen-addr]",
		Short: "Check the health of the running service",
		Args:  cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			var addr string
			if len(args) > 0 {
				addr = args[0]
			}
			return CheckHealth(command.Context(), addr)
		},
	}

	rootCmd.AddCommand(importCmd)
	importCmd.Flags().Bool("overwrite", false, "Delete the SQLite database file before importing, starting fresh")
	rootCmd.AddCommand(apiServerCmd)
	rootCmd.AddCommand(sitemapCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(healthcheckCmd)

	return rootCmd
}
