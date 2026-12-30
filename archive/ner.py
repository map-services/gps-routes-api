import json
import re
import sys
import torch
from tqdm import tqdm
from flair.nn import Classifier
from flair.splitter import SegtokSentenceSplitter

from utils import walk_files
import flair
import torch


def strip_non_alnum(s: str) -> str:
    return re.sub(r"^\W+|\W+$", "", s, flags=re.UNICODE)

if torch.backends.mps.is_available():
    flair.device = torch.device("mps")
if sys.platform == "darwin":
    torch.backends.mkldnn.enabled = False

tagger = Classifier.load("ner-fast")
splitter = SegtokSentenceSplitter()

for file in tqdm(list(walk_files("../data/backup")), desc="Adding NER", unit="record"):
    with open(file, "r") as fp:
        record = json.load(fp)

    object_id = record["objectID"]

    if "named_entities" in record:
        continue

    text = record["title"] + "\n" + record["description"] + "\n"

    for image in record.get("images", []):
        text += image.get("caption", "") + "\n"

    for detail in record.get("details", []):
        text += detail.get("content", "") + "\n"

    cleaned_lines = [line.strip() for line in text.split("\n") if line.strip()]
    cleaned_text = " ".join(cleaned_lines)

    sentences = splitter.split(cleaned_text)
    tagger.predict(sentences)

    ner = set()

    for sentence in sentences:
        for label in sentence.get_labels():
            ner.add(strip_non_alnum(label.data_point.text))

    if len(ner) > 0:
        record["named_entities"] = sorted(ner)

        with open(file, "w") as fp:
            json.dump(record, fp, indent=2)
