with open("assembly-canvas.html", "r", encoding="utf-8") as f:
    s = f.read()

s = s.replace("closest('.gn')", "closest('.hn')")

with open("assembly-canvas.html", "w", encoding="utf-8") as f:
    f.write(s)
