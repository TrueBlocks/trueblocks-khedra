package app

import (
	"fmt"
	"strings"

	sdk "github.com/TrueBlocks/trueblocks-sdk/v6"
	"github.com/urfave/cli/v2"
)

// rescrapeAction rebuilds, in place, the finalized chunks containing the given blocks
// (khedra rescrape --chain <chain> <block,block,...>). It runs only while the daemon is
// stopped; NewKhedraApp refuses to start it otherwise.
func (k *KhedraApp) rescrapeAction(c *cli.Context) error {
	if c.NArg() != 1 {
		return fmt.Errorf("rescrape needs one comma separated list of blocks, with no spaces")
	}

	if err := k.loadConfigIfInitialized(); err != nil {
		return err
	}

	chain := c.String("chain")
	ch, ok := k.config.Chains[chain]
	if !ok || !ch.Enabled {
		return fmt.Errorf("chain %s is not enabled in khedra's config", chain)
	}

	k.setChifraEnv()

	blockCnt := k.config.Services["scraper"].BatchSize
	if ch.BatchSize != nil {
		blockCnt = *ch.BatchSize
	}

	opts := sdk.ScrapeOptions{
		BlockCnt: uint64(blockCnt),
		Globals:  sdk.Globals{Chain: chain},
	}
	msgs, _, err := opts.ScrapeRescrape(rescrapeBlocks(c.Args().First()))
	for _, msg := range msgs {
		fmt.Println(msg.Msg)
	}
	return err
}

// rescrapeBlocks splits the command's comma separated list of blocks.
func rescrapeBlocks(arg string) []string {
	return strings.Split(arg, ",")
}
