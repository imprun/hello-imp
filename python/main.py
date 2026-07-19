async def main(ctx):
    previous = await ctx.state.get()
    runs = (previous if isinstance(previous, int) else 0) + 1
    await ctx.state.set(runs)
    return {"ok": True, "runtime": "python", "input": ctx.input, "runs": runs}
