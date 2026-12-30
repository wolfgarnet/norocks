package prompt

import (
	"encoding/json"
	"fmt"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/material"
)

// Own adds how the user wants work done, and that there are skills.
func Own(request agent.Request, rules []material.Given) agent.Request {
	if len(rules) > 0 {
		data, err := json.MarshalIndent(rules, "", " ")
		if err != nil {
			// Strings of our own: it can't fail.
			panic(fmt.Errorf("writing the instructions for the agent: %w", err))
		}
		request.Prompt += "\nThese are the product manager's standing instructions for work on their code, the general ones first. Let what you say and propose follow them, and say so when what is asked goes against one. They were written for doing the work: you only read and answer here, in the form asked for, and they settle nothing that is the product manager's to decide.\n<instructions>\n" + string(data) + "\n</instructions>\n"
	}
	if len(request.Skills) > 0 {
		request.Prompt += "\nYou may use the product manager's skills with the Skill tool, when one is about what is asked. You can only read here: what a skill would have you run or write, propose instead.\n"
	}
	return request
}
