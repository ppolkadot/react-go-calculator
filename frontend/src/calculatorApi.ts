export type Operation = 'add' | 'subtract' | 'multiply' | 'divide'

const unexpectedResponse = 'The calculator service returned an unexpected response.'

export async function calculate(operation: Operation, operands: [number, number]): Promise<number> {
  let response: Response
  try {
    response = await fetch('/api/calculate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ operation, operands }),
    })
  } catch {
    throw new Error('Could not reach the calculator service. Try again.')
  }

  const body: unknown = await response.json().catch(() => null)
  if (body && typeof body === 'object') {
    if (!response.ok && 'error' in body && typeof body.error === 'string' && body.error) {
      throw new Error(body.error)
    }
    if (response.ok && 'result' in body && typeof body.result === 'number' && Number.isFinite(body.result)) {
      return body.result
    }
  }
  throw new Error(unexpectedResponse)
}
