"""Small oracle for LockedDoor only. Run with standard Python assertions enabled."""
import json
from pathlib import Path

root = Path(__file__).resolve().parents[1]
project = json.loads((root / "examples/LockedDoor/project.json").read_text(encoding="utf-8"))
story = project["story"]
scene = project["scenes"][0]


def index(graph):
    nodes = {n["id"]: n for n in graph["nodes"]}
    edges = {(e["from"], e["port"]): e["to"] for e in graph["edges"]}
    assert len(nodes) == len(graph["nodes"]) and len(edges) == len(graph["edges"])
    assert all(src in nodes and dst in nodes for (src, _), dst in edges.items())
    return nodes, edges


visits, routes = index(story)
nodes, edges = index(scene["graph"])
start = story["startId"]
assert visits[start]["data"]["sceneId"] == scene["id"]
assert {x["id"] for x in scene["exits"]} == {port for src, port in routes if src == start}
for selection, expected, title in [("take", True, "Freedom"), ("leave", False, "Outside")]:
    values = {v["id"]: v["initial"] for v in project["variables"]}
    assert values["key"] is False
    current = next(k for k, v in nodes.items() if v["kind"] == "enter")
    trace = []
    for _ in range(10):
        trace.append(current)
        node = nodes[current]
        kind, data = node["kind"], node["data"]
        port = "next"
        if kind == "choice":
            assert selection in {o["id"] for o in data["options"]}
            port = selection
        elif kind == "modify":
            assert data["operation"] == "set"
            values[data["variableId"]] = data["value"]
        elif kind == "branch":
            rule, = data["condition"]["rules"]
            assert rule["op"] == "=="
            port = str(values[rule["variableId"]] is rule["value"]).lower()
        elif kind == "exit":
            ending = visits[routes[start, data["exitId"]]]
            assert ending["kind"] == "ending" and ending["data"]["title"] == title
            assert values["key"] is expected
            assert trace == ["begin", "pick"] + (["acquire"] if expected else []) + ["check", "unlock" if expected else "locked"]
            print(selection, trace, title)
            break
        else:
            assert kind == "enter"
        current = edges[current, port]
    else:
        raise AssertionError("Route failed to terminate")
