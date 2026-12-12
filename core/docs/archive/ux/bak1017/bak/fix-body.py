with open("assembly-canvas.html", "r", encoding="utf-8") as f:
    s = f.read()

s = s.replace("document.body.className = mode + '-mode';", "document.body.className = mode + '-mode';")
# It's already there

with open("assembly-canvas.html", "w", encoding="utf-8") as f:
    f.write(s)
