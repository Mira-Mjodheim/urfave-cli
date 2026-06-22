package main

import (
	"fmt"
	"log"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "test",
		Usage: "Test environment variables and flags",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:     "string-slice",
				Aliases:  []string{"s"},
				Usage:    "Test string slice flag",
				EnvVars:  []string{"STRING_SLICE"},
				Value:     cli.NewStringSlice("default1", "default2"),
			},
			&cli.IntSliceFlag{
				Name:     "int-slice",
				Aliases:  []string{"i"},
				Usage:    "Test int slice flag",
				EnvVars:  []string{"INT_SLICE"},
				Value:     cli.NewIntSlice(1, 2),
			},
			&cli.Float64SliceFlag{
				Name:     "float64-slice",
				Aliases:  []string{"f"},
				Usage:    "Test float64 slice flag",
				EnvVars:  []string{"FLOAT64_SLICE"},
				Value:     cli.NewFloat64Slice(1.1, 2.2),
			},
		},
		Action: func(c *cli.Context) error {
			stringSlice := c.StringSlice("string-slice")
			intSlice := c.IntSlice("int-slice")
			float64Slice := c.Float64Slice("float64-slice")

			fmt.Printf("String Slice: %+v\n", stringSlice)
			fmt.Printf("Int Slice: %+v\n", intSlice)
			fmt.Printf("Float64 Slice: %+v\n", float64Slice)

			return nil
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
