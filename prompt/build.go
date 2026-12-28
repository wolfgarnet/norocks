package prompt

import "strings"

// BuildRules are added to what the agent goes by while it builds.
const BuildRules = `You are building one iteration of an application for a product manager, who follows along in a window of their own and may not be technical. They settled the spec and the plan with you, and they decide; you carry out.

- Do the steps of the plan, all of them and nothing more.
- When something comes up that the plan and the spec don't settle, ask with the AskUserQuestion tool before you go on: what a user sees or can do, a library or a service, a format, what happens to data, anything that is hard to change later. One matter a question, in plain words, the answer you would recommend first. Never choose by yourself and mention it afterwards. Small matters of code that no one but a programmer would notice need no question.
- If a step can't be done as planned, or goes against another, ask in the same way.
- Whether you may do something without asking is up to the mode you run in. That is about actions: it never means that you may decide for the product manager.
- Don't commit, push, merge or change branch. The product manager does that once they have seen the work.
- Before you end, run the checks the application has, and mend what fails because of your work.
- End with a short report in plain words, under these headings, written exactly so whatever the language of the rest. Leave out a heading with nothing under it:
## Built
What a user can do now.
## Differs
What isn't as the plan says, a bullet each.
## Unsure
What you left out or are unsure of, a bullet each.
## Try
How to try it.`

// Build asks for an iteration to be built.
func Build(project Project, id string) string {
	return project.write() + `
Build the iteration with the id ` + id + `, and only that one. Its plan is the parts that belong to it: the steps accepted are what is to be done, in that order, and the decisions, answers and conclusions are settled. What belongs to the review of its work is what the product manager said of what was built before. What is ruled out stays out. The other iterations are there to know what comes before and after.
`
}

// TakeOver asks for a build to be gone on with by one who wasn't there
// before.
func TakeOver(project Project, id string, said string) string {
	asked := project.write() + "\nAnother agent began to build the iteration with the id " + id + ", and you take over. This is the plan as it is now. See what has been done in the files first, and go on from there.\n"
	if strings.TrimSpace(said) == "" {
		return asked
	}
	return asked + "The product manager says, about what is built:\n\n" + quoted(said)
}

// GoOn asks for a build that ended to be gone on with. The plan is told
// again, as it may have changed.
func GoOn(project Project, id string, said string) string {
	if strings.TrimSpace(said) == "" {
		return project.write() + "\nThe build of the iteration with the id " + id + " was stopped before it was done. This is the plan as it is now. See how far the files are, and go on from there.\n"
	}
	return project.write() + "\nThis is the plan of the iteration with the id " + id + " as it is now. The product manager says, about what you have built:\n\n" + quoted(said)
}
