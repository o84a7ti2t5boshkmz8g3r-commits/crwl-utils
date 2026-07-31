# Regenerates docs/demo.gif with charm vhs (https://github.com/charmbracelet/vhs).
#
#   go build -o /tmp/crwl ./cmd/crwl
#   vhs docs/demo.tape
#
# The tape scans real sites through api.crwl.sh: run each command once first so
# the scan cache is warm, or the spinner stretches the recording.
# On a headless or root environment set VHS_NO_SANDBOX=true first.

Output "docs/demo.gif"

Set Shell "bash"
Set FontSize 20
Set Width 1000
Set Height 700
Set Padding 24
Set Theme "Rose Pine"

Hide
Type "export PS1='$ ' && alias crwl=/tmp/crwl && clear"
Enter
Show

Sleep 800ms
Type "crwl example.com --summary"
Sleep 700ms
Enter
Sleep 4.5s
Type "crwl crwl.sh --summary"
Sleep 700ms
Enter
Sleep 5s
