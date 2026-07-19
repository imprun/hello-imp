import type { WindforceContext } from "windforce-client"

export async function main(ctx: WindforceContext) {
  const previous = ((await ctx.state.get()) as number | null) ?? 0
  const runs = previous + 1
  await ctx.state.set(runs)
  return { ok: true, runtime: "typescript", input: ctx.input, runs }
}
