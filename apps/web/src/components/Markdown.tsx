import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

import { cn } from "@/lib/utils";

const remarkPlugins = [remarkGfm];

/**
 * Renders Markdown from our content (lessons, explanations) in the reading
 * font. GitHub-flavored: tables and ~~strikethrough~~. Raw HTML is not
 * rendered, so content cannot inject markup.
 */
export function Markdown({ children, className }: { children: string; className?: string }) {
  return (
    <div className={cn("markdown", className)}>
      <ReactMarkdown remarkPlugins={remarkPlugins}>{children}</ReactMarkdown>
    </div>
  );
}
