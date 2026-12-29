package library

import "github.com/egoist/mygo/ui"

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
