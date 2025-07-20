# Changelog

## 0.2.0

- `simulate --runs` repeats a simulation over several seeds and shows how the waiting
  spreads; `--park` sends idle cars home; `--energy` costs every run from the machine.
- Waiting broken down by journeys in, out and between floors.
- Doors that begin to open as the car levels, in the round trip and the simulation.
- `shuttle` sizes express shuttles to a sky lobby, with single or double decks.
- `sensitivity` shows how the interval moves with each design choice; `stops` tabulates
  probable stops and the reversal floor.
- Service and goods groups are left out of the traffic grading.
- The report opens with a summary of every group; `--summary` writes only that.
- More slips found by `lint`, and the `files`, `units` and `uses` help topics.
- Every figure stays in the units asked for, checked by test both ways.

## 0.1.0

The first release.

- The up peak round trip time, interval, handling capacity and waiting times for floors of
  any height and population, a down peak worked from the demand on each floor, and mixed
  traffic by drawing round trips at random.
- A simulation of each group under ETA, nearest car or destination control, through
  traffic templates or journeys read from a survey, with space time diagrams and
  histograms of waiting.
- Standards of service by use, a search of car counts, sizes and speeds, and zoning.
- Rope traction and the rope safety factor by EN 81-50, the machine's power and torque,
  energy by ISO 25745-2, safety gear and buffers by EN 81-20, pit and headroom,
  firefighters lifts by EN 81-72 and escalators.
- Reports in Markdown, drawings in SVG, a JSON Schema of the building file, lint, shell
  completion and an example in the help of every command.
