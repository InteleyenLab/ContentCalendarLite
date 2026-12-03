import argparse
import csv
import sys

FORMATS = ["Practical tip", "Mini case", "Myth vs reality", "Behind the scenes", "Offer with proof", "Community question", "Weekly recap"]

def build_calendar(brand: str, channel: str, objective: str) -> list[dict[str, str]]:
    days = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]
    return [{"day": day, "channel": channel, "format": FORMATS[i], "idea": f"{brand}: {FORMATS[i]} to {objective.lower()}"} for i, day in enumerate(days)]

def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--brand", required=True)
    parser.add_argument("--channel", default="Instagram")
    parser.add_argument("--objective", default="educate")
    args = parser.parse_args()
    writer = csv.DictWriter(sys.stdout, fieldnames=["day", "channel", "format", "idea"])
    writer.writeheader()
    writer.writerows(build_calendar(args.brand, args.channel, args.objective))

if __name__ == "__main__":
    main()