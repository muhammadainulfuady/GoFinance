import type { ComponentPropDoc } from './ComponentCatalogData'

export interface PropsTableProps {
  items: ComponentPropDoc[]
}

export function PropsTable({ items }: PropsTableProps) {
  return (
    <div className="clay-card overflow-x-auto rounded-[24px]">
      <table className="w-full min-w-[540px] border-collapse text-left text-sm">
        <thead>
          <tr className="border-b border-border-subtle/75 bg-gradient-to-r from-[#e8f6ff] via-white to-[#e6faf2] text-xs font-bold uppercase tracking-wide text-ink-secondary">
            <th scope="col" className="px-4 py-3.5">
              Prop
            </th>
            <th scope="col" className="px-4 py-3.5">
              Type
            </th>
            <th scope="col" className="px-4 py-3.5">
              Default
            </th>
            <th scope="col" className="px-4 py-3.5">
              Description
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border-subtle/70">
          {items.map((prop) => (
            <tr key={prop.name} className="align-top transition-colors hover:bg-[#ecfdf5]/45">
              <td className="px-4 py-3.5 whitespace-nowrap">
                <span className="clay-badge inline-block rounded-lg border border-white/85 bg-gradient-to-br from-white via-[#d1fae5] to-[#a7f3d0]/75 px-2.5 py-0.5 font-mono text-xs font-bold text-[#065f46]">
                  {prop.name}
                </span>
              </td>
              <td className="px-4 py-3.5">
                <span className="clay-badge inline-block rounded-lg border border-white/85 bg-gradient-to-br from-white via-[#e0f2fe] to-[#bae6fd]/75 px-2.5 py-0.5 font-mono text-xs text-[#075985]">
                  {prop.type}
                </span>
              </td>
              <td className="px-4 py-3.5 whitespace-nowrap">
                <span className="clay-inset inline-block rounded-lg px-2.5 py-0.5 font-mono text-xs text-ink-secondary">
                  {prop.defaultValue}
                </span>
              </td>
              <td className="px-4 py-3.5 text-xs leading-relaxed text-ink-secondary sm:text-sm">
                {prop.description}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
