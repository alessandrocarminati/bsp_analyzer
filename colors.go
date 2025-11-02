package main
const (
        colorBlack =    "\x1b[0;30m"
        colorRed =      "\x1b[0;31m"
        colorGreen =    "\x1b[0;32m"
        colorYellow =   "\x1b[0;33m"
        colorBlue =     "\x1b[0;34m"
        colorPurple =   "\x1b[0;35m"
        colorCyan =     "\x1b[0;36m"
        colorWhite =    "\x1b[0;37m"

        colorBBlack =   "\x1b[1;30m"
        colorBRed =     "\x1b[1;31m"
        colorBGreen =   "\x1b[1;32m"
        colorBYellow =  "\x1b[1;33m"
        colorBBlue =    "\x1b[1;34m"
        colorBPurple =  "\x1b[1;35m"
        colorBCyan =    "\x1b[1;36m"
        colorBWhite =   "\x1b[1;37m"

        colorHBlack =   "\x1b[0;90m"
        colorHRed =     "\x1b[0;91m"
        colorHGreen =   "\x1b[0;92m"
        colorHYellow =  "\x1b[0;93m"
        colorHBlue =    "\x1b[0;94m"
        colorHPurple =  "\x1b[0;95m"
        colorHCyan =    "\x1b[0;96m"
        colorHWhite =   "\x1b[0;97m"

        colorBHBlack =  "\x1b[1;90m"
        colorBHRed =    "\x1b[1;91m"
        colorBHGreen =  "\x1b[1;92m"
        colorBHYellow = "\x1b[1;93m"
        colorBHBlue =   "\x1b[1;94m"
        colorBHPurple = "\x1b[1;95m"
        colorBHCyan =   "\x1b[1;96m"
        colorBHWhite =  "\x1b[1;97m"

        colorReset =    "\x1b[0m"
)
var (
	ColorPatternN =[]string {colorBlack, colorRed, colorGreen, colorYellow, colorBlue, colorPurple, colorCyan, colorWhite}
	ColorPatternB =[]string {colorBBlack, colorBRed, colorBGreen, colorBYellow, colorBBlue, colorBPurple, colorBCyan, colorBWhite}
	ColorPatternh =[]string {colorHBlack, colorHRed, colorHGreen, colorHYellow, colorHBlue, colorHPurple, colorHCyan, colorHWhite}
	ColorLevels   =[]string {colorBlack, colorRed, colorHRed, colorYellow, colorHYellow, colorCyan, colorHBlue, colorBGreen, colorHGreen}
)
