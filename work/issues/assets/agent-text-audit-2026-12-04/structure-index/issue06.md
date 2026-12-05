# A prompt that still overflows asks for a 1-token answer

## The defect

Before a Narration call, the engine cuts the history so that the prompt fits the input limit of the model. A guard then checks the prompt again. On an overflow, it drops Messages one more time, which can drop every Message of the history.

If the parts outside the history still overflow, the prompt stays over the limit. An example is a very long Input in a small context window. Then the engine computes the answer length as the room that is left in the window. That room is 0, and the engine raises it to 1. The call goes out with an overflowing prompt and an answer length of 1 token.

The engine has a failure for a prompt that does not fit, but it returns that failure only when the system prompt alone does not fit.

## Impact (inferred)

The provider most likely refuses the call with its own context-length error, or it answers with one token. In both cases the player gets a narrator failure that does not name the cause, not the context-overflow failure.

## Done when

- A prompt that does not fit after the guard fails with the context-overflow failure (or a new failure kind that names the cause) before the model call.
- A test with a fixed part larger than the input limit gets that failure, and the LLM fake gets no call.
