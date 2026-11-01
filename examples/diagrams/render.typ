#set page(width: auto, height: auto, margin: 8pt, fill: none)
#set text(font: "Roboto", size: 11pt)

#let stage(title, desc, stroke-col, fill-col, text-col) = block(
  stroke: 1pt + stroke-col,
  fill: fill-col,
  radius: 4pt,
  inset: (x: 10pt, y: 8pt),
  [
    #text(weight: "bold", fill: text-col)[#title] \
    #v(2pt)
    #text(size: 9pt)[#desc]
  ]
)

#grid(
  columns: 5,
  gutter: 10pt,
  align: center + horizon,
  stage("Source", [.dot, .mmd, \ .puml, .typ], rgb("#005dae"), rgb("#d9eaf9"), rgb("#004682")),
  [$-->$],
  stage("present", [check stamp \ run tool], rgb("#cc6a16"), rgb("#ffeddd"), rgb("#995010")),
  [$-->$],
  stage("Rendered", [SVG image \ + sha256 stamp], rgb("#25a333"), rgb("#d5f5d9"), rgb("#1c7a26")),
)
