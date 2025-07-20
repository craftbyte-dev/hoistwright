# hoistwright

Lift traffic and machinery design from the command line. hoistwright reads a building
file, the floors, who works or lives on them and the lift groups that serve them, and
works out how the lifts will handle the traffic and what their machinery must do.

- **Traffic**: the classical up peak round trip time, interval and handling capacity for
  floors of any height and population; average waiting and journey times; a down peak
  worked from the demand on each floor; mixed traffic by drawing round trips at random.
- **Simulation**: passengers drawn from traffic templates, or read from a survey, run car
  by car through a group under ETA, nearest car or destination control, with waiting time
  distributions, five minute bins, space time diagrams and histograms.
- **Design**: grading against standards of service for offices, hotels, flats, hospitals
  and schools; a search of car counts, sizes and speeds; splitting a tall building into
  zones with the fewest cars.
- **Machinery**: rope traction by the EN 81-50 cases, the rope safety factor EN 81-50
  asks, the machine's power and torque, energy by the ISO 25745-2 classes, safety gear,
  governor and buffers by EN 81-20, pit and headroom, firefighters lifts by EN 81-72, and
  escalators.

## Install

```
go install github.com/craftbyte-dev/hoistwright/cmd/hoistwright@latest
```

Go 1.23 or later; the standard library only.

## A building file

```json
{
  "name": "Quay House",
  "criteria": {"use": "office"},
  "floors": [
    {"name": "G", "level": "0 m", "entrance": true},
    {"run": "1-10", "level": "5.2 m", "height": "3.75 m", "population": 95}
  ],
  "groups": [
    {"name": "Low", "cars": 4, "serves": ["G", "1-10"], "load": "1275 kg", "speed": "2.5 m/s"}
  ]
}
```

Every quantity carries its unit, metric or US: `"3500 lb"`, `"500 fpm"`, `"12 ft"`. A
mistake is reported with the key it is in, such as `groups[0].speed`. What a group leaves
out, its acceleration and jerk, door times, transfer time and its machine, is taken from
usual practice, and the commands say when a figure was assumed. See `examples/`.

## Commands

| command | what it does |
| --- | --- |
| `info` | the floors, populations and groups |
| `rtt` | up peak round trip time, interval, handling capacity and waiting; `--peak down`, `--mix` |
| `flight` | flight times from a floor, or between every pair |
| `profile` | a car's speed and acceleration through one run, drawn with `--svg` |
| `car` | the area and rated persons of a car by EN 81-20 |
| `simulate` | a group through a traffic template, passenger by passenger |
| `replay` | a group through journeys read from a CSV survey |
| `traffic` | the traffic templates and what one asks of a group |
| `check` | grade each group against the standards of service |
| `size` | car counts, sizes and speeds that meet them |
| `zone` | split a tall building into zones |
| `traction`, `ropes`, `drive` | the machine: grip, rope safety factor, power and torque |
| `energy`, `safety`, `hoistway` | energy class, overspeed and buffers, pit and headroom |
| `firefighting` | a firefighters lift against EN 81-72 |
| `escalator` | capacity, size and ride of an escalator |
| `shuttle` | express shuttles to a sky lobby, single or double deck |
| `sensitivity`, `stops` | how the interval moves with each choice; probable stops by load |
| `section`, `report`, `compare`, `lint` | drawings, a Markdown report, two files side by side, slips |

`hoistwright help files`, `help units` and `help uses` are the reference; `hoistwright
explain` gives short notes on the rules behind the figures.

Commands that grade exit with 3 when they find something wanting, 1 when a file cannot
be read and 2 for a mistaken command line.

## Standards

The calculations follow CIBSE Guide D and Barney's Elevator Traffic Handbook for traffic,
EN 81-20 and EN 81-50 for cars, ropes and safety, ISO 25745-2 for energy, EN 81-72 for
firefighters lifts and EN 115-1 for escalators. They are design tools: the current edition
of each standard and the maker's figures govern.
