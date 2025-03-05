/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package gtfsrt

import (
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var (
	// used for flags
	url string
)

func parseGtfsRt(url string) {
	client := &http.Client{}
	req, _ := http.NewRequest("GET", url, nil)
	resp, err := client.Do(req)

	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()
	if err != nil {
		log.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	feed := gtfs.FeedMessage{}
	err = proto.Unmarshal(body, &feed)
	if err != nil {
		log.Fatal(err)
	}

	for _, entity := range feed.Entity {
		// tripUpdate := entity.GetTripUpdate()
		// trip := tripUpdate.GetTrip()
		// tripId := trip.GetTripId()
		fmt.Println(protojson.Format(entity))
	}
}

// gtfsrtCmd represents the gtfsrt command
var GtfsrtCmd = &cobra.Command{
	Use:   "gtfsrt",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {

		parseGtfsRt(url)
		return nil
	},
}

func init() {
	// initialise logging
	// logger.InitLog()

	// set flags and mark as required where neccessary
	GtfsrtCmd.Flags().StringVarP(&url, "url", "u", "", "protobuf url")
	GtfsrtCmd.MarkFlagRequired("url")
}
