package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/pflag"

	"github.com/cloudfoundry-community/ocf-scheduler-cf-plugin/client"
	"github.com/cloudfoundry-community/ocf-scheduler-cf-plugin/core"
)

// cf schedule-call CALL-NAME SCHEDULE
func ScheduleCall(services *core.Services, args []string) {
	var timezone string
	flags := pflag.NewFlagSet("schedule-call", pflag.ExitOnError)
	flags.StringVarP(&timezone, "timezone", "t", "", "Interpret Cron Expression relative to the given timezone")
	flags.Parse(args)
	args = flags.Args()
	if len(args) != 3 {
		fmt.Println("cf schedule-call [OPTIONS] CALL-NAME CRON-EXPRESSION")
		os.Exit(1)
	}

	timezone = strings.TrimSpace(timezone)
	if strings.Contains(timezone, " ") {
		fmt.Println("no spaces allowed in the timezone")
		os.Exit(1)
	}

	space, err := core.MySpace(services)
	if err != nil {
		fmt.Println("Could not get current space.")
		os.Exit(1)
	}

	name := args[1]
	cronExpression := strings.TrimSpace(args[2])
	if timezone != "" {
		cronExpression = fmt.Sprintf("CRON_TZ=%s %s", timezone, cronExpression)
	}

	call, err := client.CallNamed(services.Client, space, name)
	if err != nil {
		fmt.Printf("Could not find call named %s in space %s.\n", name, space.Name)
		os.Exit(1)
	}

	schedule, err := client.ScheduleCall(services.Client, call, cronExpression)
	if err != nil {
		fmt.Printf("Could not schedule call %s with the expression %s.\n", name, cronExpression)
		printRejection(err, cronExpression)
		os.Exit(1)
	}

	core.
		NewTable().
		Add("Call Name", "Schedule GUID", "Expression").
		Add(call.Name, schedule.GUID, schedule.Expression).
		Print()
}
