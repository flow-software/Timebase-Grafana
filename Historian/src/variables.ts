/** A dashboard variable as the tree browser shows it. */
export interface DashboardVariable {
  name: string;
  /** Its current values, which the query reads as ElementIds. */
  values: string[];
}

/** "$name" or "${name}" alone: a whole-variable pick. Returns the name, or undefined. */
export function wholeVariableName(id: string): string | undefined {
  return /^\$\{?([A-Za-z0-9_]+)\}?$/.exec(id)?.[1];
}

/** "a, b, c and 4 more", for a row's note. */
export function listOf(values: string[], max = 3): string {
  if (values.length === 0) {
    return 'no value';
  }
  const head = values.slice(0, max).join(', ');
  return values.length > max ? `${head} and ${values.length - max} more` : head;
}
