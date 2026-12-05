# Two added Rooms in one second get the same id

## The defect

When the Persona walks to a place that the map does not know, the engine adds a Room for that place and keeps it in the Swipe state. The engine makes the id of an added Room from the current Unix time in whole seconds.

So two added Rooms that are made in the same second get the same id. The second one overwrites the first in the Swipe state, and the Persona can no longer go back to the first.

## Impact (inferred)

Low. One generation adds at most one Room, because the Quantifier result has one destination. A Narration with a real model call takes more than one second. A collision needs two generations in one lineage of Swipe states inside one second, which a fast or mocked model call can reach.

## Done when

- The id of an added Room is unique in its Swipe state, whatever the time.
- A test makes two added Rooms with the same clock second and finds both in the Swipe state.
- A decision about the old ids: the stored Swipe states hold added Rooms with ids of the old form. They must still read.
