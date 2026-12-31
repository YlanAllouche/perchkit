import type { ReactNode } from 'react'

export type Row = { key: string; cells: ReactNode[] }
export function Table({ head, rows }: { head: string[]; rows: Row[] }) {
  return (
    <div className="scroller">
      <table>
        <thead>
          <tr>
            {head.map((label) => (
              <th key={label}>{label}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.key}>
              {row.cells.map((cell, i) => (
                <td key={head[i]} data-title={head[i]}>
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
