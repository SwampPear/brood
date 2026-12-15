// The AI SDK's decision shapes: a boolean takes optional true and false criteria, a choice an object from option to description, a score its levels lowest first.
export type DecisionQuestion =
  | { type: 'boolean'; instructions?: string; criteria?: { true?: string; false?: string } }
  | { type: 'choice'; instructions?: string; criteria: Record<string, string> }
  | { type: 'score'; instructions?: string; criteria: string[] }

export type DecisionAnswer =
  | { type: 'boolean'; probability: number }
  | { type: 'choice'; choice: string; probabilities?: Record<string, number> }
  | { type: 'score'; score: number; probabilities?: Record<string, number> }
  | { type: 'refusal' }

export interface DecisionRequest {
  state: unknown
  questions: Record<string, DecisionQuestion>
}
