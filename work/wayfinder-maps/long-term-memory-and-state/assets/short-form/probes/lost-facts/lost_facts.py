"""The seven lost facts: write short summaries over the older stories P (lt01) and Q (lt03).

Their stored requests have no <ConversationHistory> block, so the tool cannot find their
history cuts. As the probe of the scene entries does, this probe takes each story from its
first Message up to a last Message, splits it into calls of about `part_tokens` tokens
(`split_parts` of the tool), and chains the calls as `append_cut` does.

    python3 <this file> <candidate> <pack> <out folder> <last Message>
"""
import sys
import uuid
from pathlib import Path

sys.path.insert(0, "work/wayfinder-maps/long-term-memory-and-state/assets")
import memory_test as mt  # noqa: E402


class OldPack(mt.Pack):
    def __init__(self, folder):
        self.folder = Path(folder)
        self.story = mt.trial.read_story(self.folder)
        self.by_id = {e["id"]: e for e in self.story}


def main(candidate_path, folder, out, last):
    candidate = mt.load_candidate(candidate_path)
    pack = OldPack(folder)
    model = mt.Model("deepseek-v4.1-flash", 0.0, f"ltm18-lost-{uuid.uuid4().hex[:8]}")
    memories = mt.Memories(pack, candidate, model, Path(out))
    story = [e for e in pack.story if e["id"] <= last]
    previous = None
    for part in mt.split_parts(story, candidate["part_tokens"]):
        record = memories.stored_json(
            f"part-{part[0]['id']}", lambda part=part: memories.scene_call(part, previous)
        )
        print(record["first"], record["last"], record["failed"])
        if record["failed"]:
            break
        previous = record["entries"][-1]
    print(model.cost)


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2], sys.argv[3], int(sys.argv[4]))
