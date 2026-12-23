// PDF report generation (jsPDF + autoTable). The PDF is built from data, not by printing the screen.
import { jsPDF } from 'jspdf';
import autoTable from 'jspdf-autotable';
import { label, pdfValue, visibleKeys, SENSITIVE_KEYS } from './format';

type Color = [number, number, number];

interface ReportOptions {
  title: string;
  userName?: string;
  searchText?: string;
  metrics?: (string | number)[][] | null;
  rows?: Record<string, unknown>[];
}

const COLORS: Record<'brand' | 'text' | 'cell' | 'headFill' | 'altFill' | 'line' | 'muted', Color> = {
  brand: [28, 54, 88],
  text: [45, 55, 72],
  cell: [40, 50, 65],
  headFill: [235, 241, 248],
  altFill: [248, 250, 252],
  line: [220, 226, 234],
  muted: [110, 120, 135],
};

function drawHeader(
  doc: jsPDF,
  { title, userName, margin, pageWidth }: { title: string; userName?: string; margin: number; pageWidth: number },
) {
  doc.setFillColor(...COLORS.brand);
  doc.rect(0, 0, pageWidth, 30, 'F');
  doc.setTextColor(255, 255, 255);
  doc.setFont('helvetica', 'bold');
  doc.setFontSize(16);
  doc.text('MyERP', margin, 12);
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(9);
  doc.text(title, margin, 20);
  doc.setFontSize(8);
  doc.text(`Generated: ${new Date().toLocaleString('en-PK')}`, pageWidth - margin, 12, { align: 'right' });
  doc.text(`Prepared for: ${userName || 'User'}`, pageWidth - margin, 20, { align: 'right' });
}

function drawFooters(doc: jsPDF, margin: number, pageWidth: number) {
  const pageCount = doc.getNumberOfPages();
  for (let page = 1; page <= pageCount; page++) {
    doc.setPage(page);
    const pageHeight = doc.internal.pageSize.getHeight();
    doc.setDrawColor(...COLORS.line);
    doc.line(margin, pageHeight - 11, pageWidth - margin, pageHeight - 11);
    doc.setTextColor(...COLORS.muted);
    doc.setFontSize(7);
    doc.text('MyERP · Confidential business report', margin, pageHeight - 6);
    doc.text(`Page ${page} of ${pageCount}`, pageWidth - margin, pageHeight - 6, { align: 'right' });
  }
}

const baseTableStyle = {
  theme: 'grid' as const,
  headStyles: { fillColor: COLORS.headFill, textColor: COLORS.brand, fontStyle: 'bold' as const },
  alternateRowStyles: { fillColor: COLORS.altFill },
};

/**
 * Builds a report and opens it in a preview window.
 * Pass `metrics` ([[name, value], ...]) for a summary report, or `rows` for a list report.
 * Returns 'opened' or 'blocked' (pop-up blocked). Throws on any other failure.
 */
export function openPdfPreview({ title, userName, searchText = '', metrics = null, rows = [] }: ReportOptions): 'opened' | 'blocked' {
  const isSummary = Array.isArray(metrics);
  const keys = isSummary ? [] : visibleKeys(rows, SENSITIVE_KEYS);
  const landscape = !isSummary && rows.length > 0 && keys.length > 6;

  const doc = new jsPDF({ orientation: landscape ? 'landscape' : 'portrait', unit: 'mm', format: 'a4', compress: true });
  const pageWidth = doc.internal.pageSize.getWidth();
  const margin = 14;

  drawHeader(doc, { title, userName, margin, pageWidth });

  doc.setTextColor(...COLORS.text);
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(8);
  let startY = 38;
  if (searchText.trim() && !isSummary) {
    doc.text(`Search filter: ${searchText.trim()}`, margin, startY);
    startY += 6;
  }

  if (isSummary) {
    autoTable(doc, {
      ...baseTableStyle,
      startY,
      head: [['Metric', 'Value']],
      body: metrics ?? [],
      margin: { left: margin, right: margin },
      styles: { font: 'helvetica', fontSize: 9, cellPadding: 3, textColor: COLORS.cell },
      columnStyles: { 0: { cellWidth: 90 }, 1: { halign: 'right' } },
    });
  } else {
    autoTable(doc, {
      ...baseTableStyle,
      startY,
      head: [keys.map(label)],
      body: rows.map((row) => keys.map((key) => pdfValue(key, row[key]))),
      margin: { left: margin, right: margin, top: 36, bottom: 16 },
      styles: { font: 'helvetica', fontSize: landscape ? 7 : 8, cellPadding: 2.3, overflow: 'linebreak', textColor: COLORS.cell },
      showHead: 'everyPage',
    });
  }

  drawFooters(doc, margin, pageWidth);

  const blobUrl = URL.createObjectURL(doc.output('blob'));
  const preview = window.open(blobUrl, '_blank', 'popup=yes,width=1100,height=850,resizable=yes,scrollbars=yes');
  if (!preview) {
    URL.revokeObjectURL(blobUrl);
    return 'blocked';
  }
  // The PDF viewer owns the Blob URL for this preview window; do not revoke it early.
  return 'opened';
}
