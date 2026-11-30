/** A plugin's P&L line in its own sign (RPT-39): a cost shows "−" and its size. */
export const signed = (v: string): { sign: '+' | '−'; amount: string } =>
  v.trim().startsWith('-') ? { sign: '−', amount: v.trim().slice(1) } : { sign: '+', amount: v }
