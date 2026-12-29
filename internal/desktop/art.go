package desktop

import "github.com/egoist/mygo/ui"

func outline(path string) *ui.SVG {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24">` +
		`<path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" d="`
	return ui.MustParseSVG([]byte(svg + path + `"/></svg>`))
}

var (
	logo = ui.MustParseSVG([]byte(`<svg viewBox="0 0 36 36" width="36" height="36" xmlns="http://www.w3.org/2000/svg">
    <path fill="none" stroke="#ff6847" stroke-width="4.5" stroke-linecap="round" d="M5 11 A14 14 0 1 1 4 19"/>
    <path fill="none" stroke="#ff6847" stroke-width="4" stroke-linejoin="round" stroke-linecap="round" d="M5 4v8h8"/>
    <path fill="#ff7653" d="M15 13Q15 12 16 12.5 L24 17.2Q25.5 18 24 19L16 23.6Q15 24 15 23Z"/></svg>`))
	globeIcon   = outline("M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0M3 12h18 M12 3C6 6 6 18 12 21C18 18 18 6 12 3Z")
	folderIcon  = outline("M3 19V5Q3 4 5 4H10L13 7H20Q21 7 21 8V18Q21 20 19 20H5Q3 20 3 19ZM3 10H21")
	importIcon  = outline("M12 16V3M7 8l5 -5 5 5M4 14v5q0 2 2 2h12q2 0 2 -2v-5")
	arrowIcon   = outline("M4 12H20M13 5L20 12L13 19")
	backIcon    = outline("M20 12H4M11 5L4 12L11 19")
	closeIcon   = outline("M5 5L19 19M5 19L19 5")
	lockIcon    = outline("M5 11H19V21H5ZM8 11V7a4 4 0 0 1 8 0V11M12 15V17")
	filmIcon    = outline("M3 4H21V20H3ZM8 4V20M16 4V20M3 9H8M3 15H8M16 9H21M16 15H21")
	undoIcon    = outline("M9 5L4 10L9 15 M4 10H14a6 6 0 0 1 6 6V19")
	redoIcon    = outline("M15 5L20 10L15 15 M20 10H10a6 6 0 0 0 -6 6V19")
	copyIcon    = outline("M9 9H21V21H9ZM5 15H3V3H15V5")
	compareIcon = outline("M3 5H21V19H3ZM12 5V19")
	tickIcon    = outline("M4 12L9 17L20 6")
	repeatIcon  = outline("M4 5V11H10M4 11a8 8 0 1 1 1 6")
	pauseIcon   = outline("M8 5V19M16 5V19")
	playIcon    = outline("M6 4L20 12L6 20Z")
	stopIcon    = outline("M5 5H19V19H5Z")
	flagIcon    = outline("M5 21V4H19L16 9L19 14H5")
	trashIcon   = outline("M4 6H20M9 6V3H15V6M6 6L7 21H17L18 6M10 10V17M14 10V17")
	micIcon     = outline("M9 6a3 3 0 1 1 6 0V12a3 3 0 1 1 -6 0ZM5 11a7 7 0 0 0 14 0M12 18V21M9 21H15")
	exportIcon  = outline("M5 10V20H19V14M11 13L20 4M12 4H20V12")
	monitorIcon = outline("M3 4H21V17H3ZM8 21H16M12 17V21")
	paneIcon    = outline("M3 5H21V19H3ZM3 10H21M6 7.5H7")
	addIcon     = outline("M5 12H19M12 5V19")
	checkIcon   = outline("M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0M8 12L11 15L16 9")
)

const artHead = `<svg xmlns="http://www.w3.org/2000/svg" width="180" height="108" viewBox="0 0 180 108">
<defs>
<linearGradient id="sky" x1="0%" y1="0%" x2="82%" y2="100%">
<stop stop-color="#7357d7"/><stop offset=".53" stop-color="#f2898a"/><stop offset="1" stop-color="#ffc885"/>
</linearGradient>
<linearGradient id="water" x1="0%" y1="0%" x2="80%" y2="100%">
<stop stop-color="#313168"/><stop offset="1" stop-color="#a960ae"/></linearGradient>
<linearGradient id="panel" x1="0%" y1="0%" x2="100%" y2="100%">
<stop stop-color="#9db5ff"/><stop offset="1" stop-color="#7163d9"/></linearGradient>
<linearGradient id="sea" x1="0%" y1="0%" x2="100%" y2="100%">
<stop stop-color="#269483"/><stop offset="1" stop-color="#95efe8"/></linearGradient>
</defs>`

const cursorShape = `<path fill="#fff" stroke="#1c1d24" stroke-width="1.5" stroke-linejoin="round"
 d="M119 56L140 71L129 73L124 83Z"/></svg>`

var displayArt = ui.MustParseSVG([]byte(artHead + `
<rect x="30" y="11" width="120" height="75" rx="8" fill="#29283a" stroke="#d3c5ff" stroke-width="2"/>
<rect x="35" y="16" width="110" height="65" rx="4" fill="url(#sky)"/>
<circle cx="96" cy="51" r="13" fill="#ffe5bc"/>
<path d="M35 58Q57 38 76 58T110 61T145 54V77Q145 81 141 81H39Q35 81 35 77Z" fill="url(#water)"/>
<path d="M35 71Q54 58 74 66T103 68T145 71V77Q145 81 141 81H39Q35 81 35 77Z" fill="#392e60"/>
<path d="M90 86V95M74 96H106" stroke="#c7bddf" stroke-width="3" stroke-linecap="round"/>
</svg>`))

var windowArt = ui.MustParseSVG([]byte(artHead + `
<rect x="27" y="16" width="95" height="63" rx="7" fill="#434478" stroke="#888acf" stroke-width="1.5"/>
<path d="M28 29H121" stroke="#888acf"/><circle cx="36" cy="23" r="1.8" fill="#a8abff"/>
<rect x="50" y="30" width="101" height="63" rx="7" fill="url(#panel)" stroke="#d2dbff" stroke-width="1.5"/>
<path d="M50 44H151" stroke="#465094" stroke-opacity=".65"/>
<g fill="#373872"><circle cx="58" cy="37" r="1.8"/><circle cx="64" cy="37" r="1.8"/>
<circle cx="70" cy="37" r="1.8"/></g>
<rect x="59" y="52" width="29" height="32" rx="4" fill="#f4eeff" fill-opacity=".82"/>
<path d="M97 55H132M97 64H120M97 73H111" stroke="#f1ebff" stroke-width="3" stroke-linecap="round"/>
` + cursorShape))

var regionArt = ui.MustParseSVG([]byte(artHead + `
<rect x="30" y="17" width="120" height="73" rx="7" fill="#223e44" stroke="#548d8a" stroke-width="1.5"/>
<path d="M31 59L55 49L79 64L110 39L149 67V83Q149 89 143 89H37Q31 89 31 83Z" fill="#315e61"/>
<rect x="47" y="29" width="85" height="49" fill="url(#sea)" />
<path d="M47 53L55 49L79 64L110 39L132 55V78H47Z" fill="#217177"/>
<circle cx="72" cy="44" r="8" fill="#cff6da"/>
<rect x="47" y="29" width="85" height="49" fill="none" stroke="white" stroke-width="1.5" stroke-dasharray="4 3"/>
<path d="M43 25H51V33H43ZM127 25H135V33H127ZM43 74H51V82H43ZM127 74H135V82H127Z" fill="#d4fffc"/>
` + cursorShape))
