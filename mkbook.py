#!/usr/bin/env python3
"""
mkbook.py - Convert Go tutorial into a professional PDF book
Transforms tutorial format into book/chapter format with proper formatting
Uses markdown2 for true markdown parsing with syntax highlighting and advanced character handling
"""

import html
import os
import re
import sys
from datetime import datetime
from pathlib import Path
from xml.sax.saxutils import escape

try:
    from PIL import Image as PILImage
except ImportError:
    PILImage = None

try:
    import markdown2
except ImportError:
    print("ERROR: markdown2 not installed. Run: pip install markdown2")
    sys.exit(1)

try:
    from pygments import highlight
    from pygments.lexers import get_lexer_by_name, PythonLexer
    from pygments.formatters import HtmlFormatter
    PYGMENTS_AVAILABLE = True
except ImportError:
    print("WARNING: Pygments not available. Code syntax highlighting disabled.")
    PYGMENTS_AVAILABLE = False

from reportlab.lib.colors import HexColor, grey, Color
from reportlab.lib.enums import TA_CENTER, TA_JUSTIFY, TA_LEFT
from reportlab.lib.pagesizes import letter
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import inch
from reportlab.platypus import (
    Image, PageBreak, Paragraph, SimpleDocTemplate,
    Spacer, Table, TableStyle, Preformatted, KeepTogether, HRFlowable
)
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.lib import colors

# Configuration
BASE_DIR = Path(__file__).parent
SRC_DIR = BASE_DIR / "src"
OUTPUT_FILE = BASE_DIR / "Go_For_Newbies_2026.pdf"
BOOK_COVER = SRC_DIR / "book_cover.png"
CUSTOM_FONT = SRC_DIR / "font.ttf"

# Unicode character mapping - replace problematic chars with safe alternatives
UNICODE_MAP = {
    '→': ' -> ',
    '←': ' <- ',
    '↔': ' <-> ',
    '⇒': ' => ',
    '⇐': ' <= ',
    '⇔': ' <=> ',
    '—': '--',
    '–': '-',
    '•': '* ',
    '◦': 'o ',
    '▪': '* ',
    '■': '[] ',
    '□': '[] ',
    '★': '* ',
    '✓': '[X] ',
    '✗': '[X] ',
    '✔': '[X] ',
    '✘': '[X] ',
    '…': '...',
    '±': '+/-',
    '×': 'x',
    '÷': '/',
    # Tab/whitespace character
    '▯': '    ',  # Render as 4 spaces
    # Tree drawing characters
    '├': '|-',
    '├─': '|-',
    '│': '|',
    '└': '_|',
    '┌': '_',
    '┐': '_',
    '┘': '_',
    '─': '-',
    '┤': '-|',
    '┬': '-+-',
    '┴': '-+-',
    '┼': '+',
    '┅': '...',
    '┆': '|',
    '┇': '|',
    '┈': '...',
    '┉': '...',
    '┊': '|',
    '┋': '|',
}

# Register custom font with fallback to universal fonts
BODY_FONT = "Helvetica"
BODY_FONT_BOLD = "Helvetica-Bold"
CODE_FONT = "Courier"

# Try to load custom font if available
if CUSTOM_FONT.exists():
    try:
        pdfmetrics.registerFont(TTFont("CustomFont", str(CUSTOM_FONT)))
        BODY_FONT = "CustomFont"
        BODY_FONT_BOLD = "CustomFont"
        CODE_FONT = "CustomFont"
        print(f"✓ Loaded custom font from {CUSTOM_FONT}")
    except Exception as e:
        print(f"Warning: Could not load custom font {CUSTOM_FONT}: {e}")
        print(f"  Using standard fonts instead")

# Page styling
PAGE_WIDTH, PAGE_HEIGHT = letter
MARGIN_LEFT = 0.75 * inch
MARGIN_RIGHT = 0.75 * inch
MARGIN_TOP = 1 * inch
MARGIN_BOTTOM = 0.75 * inch

# Color scheme
PRIMARY_COLOR = HexColor("#0088FF")
SECONDARY_COLOR = HexColor("#333333")
ACCENT_COLOR = HexColor("#FF6B35")
LIGHT_GRAY = HexColor("#F5F5F5")

# Modules to include in order
MODULES = [
    "00_start_here",
    "01_fundamentals",
    "02_core_go_language",
    "03_structs_interfaces",
    "04_concurrency_deep_dive",
    "05_standard_library_mastery",
    "06_backend_development",
    "07_system_design_go",
    "08_real_world_projects",
    "09_advanced_patterns",
    "10_interview_preparation",
    "11_capstone_project",
]

# Chapter mapping - convert tutorial format to book chapters
CHAPTER_NAMES = {
    "00_start_here": "Chapter 1: Getting Started",
    "01_fundamentals": "Chapter 2: Go Fundamentals",
    "02_core_go_language": "Chapter 3: Core Go Language",
    "03_structs_interfaces": "Chapter 4: Structs and Interfaces",
    "04_concurrency_deep_dive": "Chapter 5: Concurrency Deep Dive",
    "05_standard_library_mastery": "Chapter 6: Standard Library Mastery",
    "06_backend_development": "Chapter 7: Backend Development",
    "07_system_design_go": "Chapter 8: System Design with Go",
    "08_real_world_projects": "Chapter 9: Real-World Projects",
    "09_advanced_patterns": "Chapter 10: Advanced Patterns",
    "10_interview_preparation": "Chapter 11: Interview Preparation",
    "11_capstone_project": "Chapter 12: Capstone Project",
}


class BookBuilder:
    def __init__(self):
        self.doc = None
        self.styles = getSampleStyleSheet()
        self._init_custom_styles()
        self.story = []
        self.toc_entries = []
        self.current_chapter = 0
        self.chapter_anchors = {}  # Maps chapter names to their starting page numbers

    def _init_custom_styles(self):
        """Initialize custom paragraph styles for book formatting"""

        # Title style
        self.styles.add(
            ParagraphStyle(
                name="BookTitle",
                parent=self.styles["Heading1"],
                fontSize=36,
                textColor=SECONDARY_COLOR,
                spaceAfter=6,
                alignment=TA_CENTER,
                fontName=BODY_FONT_BOLD,
            )
        )

        # Subtitle style
        self.styles.add(
            ParagraphStyle(
                name="BookSubtitle",
                parent=self.styles["Normal"],
                fontSize=16,
                textColor=PRIMARY_COLOR,
                spaceAfter=12,
                alignment=TA_CENTER,
                fontName=BODY_FONT,
            )
        )

        # Chapter heading
        self.styles.add(
            ParagraphStyle(
                name="ChapterHeading",
                parent=self.styles["Heading1"],
                fontSize=28,
                textColor=PRIMARY_COLOR,
                spaceAfter=6,
                spaceBefore=12,
                fontName=BODY_FONT_BOLD,
                alignment=TA_LEFT,
            )
        )

        # Section heading
        self.styles.add(
            ParagraphStyle(
                name="SectionHeading",
                parent=self.styles["Heading2"],
                fontSize=16,
                textColor=PRIMARY_COLOR,
                spaceAfter=6,
                spaceBefore=10,
                fontName=BODY_FONT_BOLD,
            )
        )

        # Body text
        self.styles.add(
            ParagraphStyle(
                name="CustomBodyText",
                parent=self.styles["BodyText"],
                fontSize=11,
                alignment=TA_JUSTIFY,
                spaceAfter=10,
                leading=16,
                fontName=BODY_FONT,
            )
        )

        # Code block style (with rounded border)
        self.styles.add(
            ParagraphStyle(
                name="CodeBlock",
                parent=self.styles["Normal"],
                fontSize=11,
                fontName=CODE_FONT,
                textColor=HexColor("#1a1a1a"),
                backColor=HexColor("#F8F8F8"),
                leftIndent=12,
                rightIndent=12,
                spaceAfter=10,
                spaceBefore=8,
                leading=11,
                borderColor=HexColor("#4A7BA7"),
                borderWidth=1,
                borderPadding=10,
                borderRadius=6,
            )
        )

        # Code block style with border (for Go code - same as CodeBlock now)
        self.styles.add(
            ParagraphStyle(
                name="CodeBlockGo",
                parent=self.styles["Normal"],
                fontSize=11,
                fontName=CODE_FONT,
                textColor=HexColor("#1a1a1a"),
                backColor=HexColor("#F8F8F8"),
                leftIndent=12,
                rightIndent=12,
                spaceAfter=10,
                spaceBefore=8,
                leading=11,
                borderColor=HexColor("#4A7BA7"),
                borderWidth=1,
                borderPadding=10,
                borderRadius=6,
            )
        )

        # Subsection heading
        self.styles.add(
            ParagraphStyle(
                name="SubsectionHeading",
                parent=self.styles["Heading3"],
                fontSize=13,
                textColor=SECONDARY_COLOR,
                spaceAfter=6,
                spaceBefore=8,
                fontName=BODY_FONT_BOLD,
            )
        )

        # Blockquote style
        self.styles.add(
            ParagraphStyle(
                name="Blockquote",
                parent=self.styles["BodyText"],
                fontSize=10,
                textColor=HexColor("#666666"),
                leftIndent=24,
                rightIndent=12,
                spaceAfter=8,
                leading=14,
                fontName=BODY_FONT,
                borderColor=PRIMARY_COLOR,
                borderWidth=2,
                borderPadding=10,
                borderRadius=4,
            )
        )

        # List bullet style
        self.styles.add(
            ParagraphStyle(
                name="BulletList",
                parent=self.styles["BodyText"],
                fontSize=11,
                leftIndent=24,
                rightIndent=12,
                spaceAfter=4,
                leading=15,
                fontName=BODY_FONT,
            )
        )

        # Numbered list style
        self.styles.add(
            ParagraphStyle(
                name="NumberedList",
                parent=self.styles["BodyText"],
                fontSize=11,
                leftIndent=24,
                rightIndent=12,
                spaceAfter=4,
                leading=15,
                fontName=BODY_FONT,
            )
        )

        # Note/highlight style
        self.styles.add(
            ParagraphStyle(
                name="Note",
                parent=self.styles["BodyText"],
                fontSize=10,
                textColor=SECONDARY_COLOR,
                backColor=HexColor("#FFF9E6"),
                leftIndent=12,
                rightIndent=12,
                spaceAfter=8,
                leading=14,
                fontName=BODY_FONT,
                borderColor=HexColor("#FFD700"),
                borderWidth=1,
                borderPadding=8,
            )
        )

    def _sanitize_text(self, text):
        """
        SANITIZE TEXT - Remove all unicode characters that could cause broken rendering
        Converts problematic unicode to safe ASCII alternatives
        """
        for unicode_char, replacement in UNICODE_MAP.items():
            text = text.replace(unicode_char, replacement)
        
        # Additional safeguard: remove any remaining non-ASCII characters except basics
        text = ''.join(char if ord(char) < 128 or char in 'àâäçèéêëìîïñòôöùûüýÿ€' else '?' 
                       for char in text)
        
        return text

    def _markdown_to_html(self, content):
        """
        TRUE MARKDOWN ENGINE: Use markdown2 to parse markdown to HTML
        Supports: tables, fenced-code-blocks, strikethrough, task_lists, and more
        """
        if not content.strip():
            return ""
        
        try:
            html_content = markdown2.markdown(
                content,
                extras=['tables', 'fenced-code-blocks', 'strikethrough', 
                        'task_lists', 'cuddled-lists', 'header-ids']
            )
            return html_content
        except Exception as e:
            print(f"WARNING: markdown2 parsing error: {e}")
            # Fallback to manual parsing if markdown2 fails
            return content

    def _highlight_code(self, code, language='go'):
        """Syntax highlight code using Pygments"""
        if not PYGMENTS_AVAILABLE:
            return escape(code)
        
        try:
            lexer = get_lexer_by_name(language)
        except:
            # Fallback lexer
            lexer = PythonLexer()
        
        try:
            # Use inline formatter without HTML wrapping
            from pygments.formatters import TerminalFormatter
            highlighted = highlight(code, lexer, TerminalFormatter())
            return escape(highlighted)
        except:
            return escape(code)

    def _parse_markdown_content(self, html_content):
        """
        Parse markdown2 HTML output into reportlab flowables
        Handles: <p>, <h1-6>, <code>, <pre>, <ul>, <ol>, <table>, <blockquote>, <hr>
        """
        if not html_content.strip():
            return
        
        # Remove script/style tags
        html_content = re.sub(r'<script.*?</script>', '', html_content, flags=re.DOTALL)
        html_content = re.sub(r'<style.*?</style>', '', html_content, flags=re.DOTALL)
        
        # Process content line by line to handle mixed content better
        lines = html_content.split('\n')
        i = 0
        
        while i < len(lines):
            line = lines[i].strip()
            
            # Skip empty lines
            if not line:
                i += 1
                continue
            
            # Heading level 1
            if line.startswith('<h1'):
                match = re.search(r'<h1[^>]*>(.*?)</h1>', line, re.DOTALL)
                if match:
                    text = match.group(1)
                    text = self._sanitize_text(html.unescape(text))
                    text = self._format_inline_html(text)
                    self.story.append(Paragraph(f"<b>{text}</b>", self.styles["ChapterHeading"]))
                    # Add horizontal rule underneath
                    try:
                        hr = HRFlowable(width="100%", thickness=3, color=PRIMARY_COLOR)
                        self.story.append(hr)
                    except:
                        pass
                    self.story.append(Spacer(1, 0.15 * inch))
                i += 1
                continue
            
            # Heading level 2
            if line.startswith('<h2'):
                match = re.search(r'<h2[^>]*>(.*?)</h2>', line, re.DOTALL)
                if match:
                    text = match.group(1)
                    text = self._sanitize_text(html.unescape(text))
                    text = self._format_inline_html(text)
                    self.story.append(Paragraph(f"<b>{text}</b>", self.styles["SectionHeading"]))
                    # Add horizontal rule underneath
                    try:
                        hr = HRFlowable(width="100%", thickness=2, color=ACCENT_COLOR)
                        self.story.append(hr)
                    except:
                        pass
                    self.story.append(Spacer(1, 0.1 * inch))
                i += 1
                continue
            
            # Heading level 3-6
            if re.match(r'<h[3-6]', line):
                match = re.search(r'<h[3-6][^>]*>(.*?)</h[3-6]>', line, re.DOTALL)
                if match:
                    text = match.group(1)
                    text = self._sanitize_text(html.unescape(text))
                    text = self._format_inline_html(text)
                    self.story.append(Paragraph(f"<b>{text}</b>", self.styles["SubsectionHeading"]))
                    # Add thin horizontal rule underneath
                    try:
                        hr = HRFlowable(width="100%", thickness=1, color=HexColor("#CCCCCC"))
                        self.story.append(hr)
                    except:
                        pass
                    self.story.append(Spacer(1, 0.08 * inch))
                i += 1
                continue
            
            # Code block (pre/code)
            if line.startswith('<pre'):
                code_text = line
                # Collect multi-line code blocks
                while i < len(lines) and '</pre>' not in code_text:
                    i += 1
                    if i < len(lines):
                        code_text += '\n' + lines[i]
                
                # Extract code and detect language
                match = re.search(r'<pre[^>]*>(.*?)</pre>', code_text, re.DOTALL)
                if match:
                    code = match.group(1)
                    
                    # Detect language from code class attribute
                    lang_match = re.search(r'class="[^"]*language-(\w+)[^"]*"', code_text)
                    language = lang_match.group(1) if lang_match else 'text'
                    
                    # Remove <code> tags if present
                    code = re.sub(r'<code[^>]*>(.*?)</code>', r'\1', code, flags=re.DOTALL)
                    # CRITICAL: Remove ALL HTML tags (Pygments spans, br, etc.)
                    code = re.sub(r'<[^>]+>', '', code)
                    # Decode HTML entities
                    code = html.unescape(code).strip()
                    # Sanitize remaining unicode characters
                    code = self._sanitize_text(code)
                    
                    # Use CodeBlock style for all - now all have rounded borders
                    code_style = "CodeBlock"
                    
                    try:
                        self.story.append(Preformatted(code, self.styles[code_style]))
                    except:
                        # Fallback
                        self.story.append(Paragraph(f"<font face='Courier' size='9'>{escape(code)}</font>", 
                                                   self.styles["Normal"]))
                    self.story.append(Spacer(1, 0.12 * inch))
                i += 1
                continue
            
            # Paragraph
            if line.startswith('<p'):
                p_text = line
                # Collect multi-line paragraphs
                while i < len(lines) and '</p>' not in p_text:
                    i += 1
                    if i < len(lines):
                        p_text += ' ' + lines[i].strip()
                
                match = re.search(r'<p[^>]*>(.*?)</p>', p_text, re.DOTALL)
                if match:
                    text = match.group(1)
                    text = html.unescape(text)
                    text = self._sanitize_text(text)
                    text = self._format_inline_html(text)
                    if text.strip():
                        self.story.append(Paragraph(text, self.styles["CustomBodyText"]))
                i += 1
                continue
            
            # Unordered list
            if line.startswith('<ul'):
                ul_content = line
                # Collect list items
                while i < len(lines) and '</ul>' not in ul_content:
                    i += 1
                    if i < len(lines):
                        ul_content += '\n' + lines[i]
                
                items = re.findall(r'<li[^>]*>(.*?)</li>', ul_content, re.DOTALL)
                for item in items:
                    item_text = html.unescape(item).strip()
                    item_text = self._sanitize_text(item_text)
                    item_text = self._format_inline_html(item_text)
                    self.story.append(Paragraph(f"<b>*</b> {item_text}", self.styles["BulletList"]))
                self.story.append(Spacer(1, 0.08 * inch))
                i += 1
                continue
            
            # Ordered list
            if line.startswith('<ol'):
                ol_content = line
                # Collect list items
                while i < len(lines) and '</ol>' not in ol_content:
                    i += 1
                    if i < len(lines):
                        ol_content += '\n' + lines[i]
                
                items = re.findall(r'<li[^>]*>(.*?)</li>', ol_content, re.DOTALL)
                for idx, item in enumerate(items, 1):
                    item_text = html.unescape(item).strip()
                    item_text = self._sanitize_text(item_text)
                    item_text = self._format_inline_html(item_text)
                    self.story.append(Paragraph(f"{idx}. {item_text}", self.styles["NumberedList"]))
                self.story.append(Spacer(1, 0.08 * inch))
                i += 1
                continue
            
            # Blockquote
            if line.startswith('<blockquote'):
                bq_content = line
                # Collect blockquote
                while i < len(lines) and '</blockquote>' not in bq_content:
                    i += 1
                    if i < len(lines):
                        bq_content += '\n' + lines[i]
                
                match = re.search(r'<blockquote[^>]*>(.*?)</blockquote>', bq_content, re.DOTALL)
                if match:
                    text = match.group(1)
                    text = html.unescape(text).strip()
                    text = self._sanitize_text(text)
                    text = self._format_inline_html(text)
                    self.story.append(Paragraph(text, self.styles["Blockquote"]))
                    self.story.append(Spacer(1, 0.08 * inch))
                i += 1
                continue
            
            # Horizontal rule
            if line.startswith('<hr'):
                self.story.append(Spacer(1, 0.08 * inch))
                try:
                    hr = HRFlowable(width="100%", thickness=1, color=HexColor("#CCCCCC"))
                    self.story.append(hr)
                except:
                    pass
                self.story.append(Spacer(1, 0.08 * inch))
                i += 1
                continue
            
            i += 1

    def _format_inline_html(self, html_text):
        """Format HTML inline elements - ReportLab safe conversion"""
        # ReportLab Paragraph supports: <b>, <i>, <u>, <br/>, <font>, <img>
        # Convert markdown HTML to ReportLab-compatible HTML
        
        # Strong/bold
        html_text = re.sub(r'<strong>(.*?)</strong>', r'<b>\1</b>', html_text, flags=re.DOTALL)
        # Already has <b> tags
        
        # Emphasis/italic
        html_text = re.sub(r'<em>(.*?)</em>', r'<i>\1</i>', html_text, flags=re.DOTALL)
        # Already has <i> tags
        
        # Strikethrough - ReportLab doesn't support <strike>, use line-through via font tag
        html_text = re.sub(r'<del>(.*?)</del>', r'<i>\1</i>', html_text, flags=re.DOTALL)
        html_text = re.sub(r'<strike>(.*?)</strike>', r'<i>\1</i>', html_text, flags=re.DOTALL)
        
        # Code - IMPORTANT: Strip ALL HTML tags from code content (Pygments spans, etc.)
        def process_code(match):
            code_content = match.group(1)
            # Remove ALL HTML tags from code
            code_content = re.sub(r'<[^>]+>', '', code_content)
            code_content = html.unescape(code_content)
            return f'<font face="Courier" size="9" color="#2C3E50">{escape(code_content)}</font>'
        
        html_text = re.sub(r'<code>(.*?)</code>', process_code, html_text, flags=re.DOTALL)
        
        # Links - just remove href since PDF doesn't support links easily
        html_text = re.sub(r'<a[^>]*>(.*?)</a>', r'\1', html_text, flags=re.DOTALL)
        
        # Line breaks - keep br tags
        html_text = html_text.replace('<br/>', '<br/>')
        html_text = html_text.replace('<br>', '<br/>')
        
        # Remove any remaining unknown HTML tags but preserve content
        html_text = re.sub(r'<[^>]+>', '', html_text)
        
        return html_text

    def add_table_of_contents(self):
        """Generate automatic Table of Contents with clickable links"""
        self.story.append(Paragraph("Table of Contents", self.styles["ChapterHeading"]))
        self.story.append(Spacer(1, 0.1 * inch))
        
        # Add chapter entries (first 12 are chapters)
        num_chapters = len(MODULES)
        for idx in range(num_chapters):
            entry_name, anchor_id = self.toc_entries[idx]
            self.story.append(Paragraph(f'<u><font color="#0088FF">{entry_name}</font></u>', 
                                      self.styles["BulletList"]))
        
        # Add solutions section header
        if num_chapters < len(self.toc_entries):
            self.story.append(Spacer(1, 0.08 * inch))
            self.story.append(Paragraph(f'<b><u><font color="#0088FF">Solutions</font></u></b>', 
                                      self.styles["BulletList"]))
            self.story.append(Spacer(1, 0.05 * inch))
            
            # Add solution entries
            for idx in range(num_chapters, len(self.toc_entries)):
                entry_name, anchor_id = self.toc_entries[idx]
                self.story.append(Paragraph(f'<u><font color="#0088FF">{entry_name}</font></u>', 
                                          self.styles["BulletList"]))
        
        self.story.append(PageBreak())

    def add_title_page(self):
        """Add book cover page - full page cover image only"""
        # Add cover image to fill the entire page
        if BOOK_COVER.exists():
            try:
                # Calculate dimensions to fit within page with safety margin
                max_width = PAGE_WIDTH - MARGIN_LEFT - MARGIN_RIGHT - 0.2 * inch
                max_height = PAGE_HEIGHT - MARGIN_TOP - MARGIN_BOTTOM - 0.2 * inch
                
                # If PIL available, get actual image dimensions for proper scaling
                if PILImage:
                    try:
                        pil_img = PILImage.open(str(BOOK_COVER))
                        img_width, img_height = pil_img.size
                        aspect_ratio = img_width / img_height
                        
                        # Scale to fit while maintaining aspect ratio
                        if aspect_ratio > max_width / max_height:
                            # Width is limiting factor
                            scale_width = max_width
                            scale_height = max_width / aspect_ratio
                        else:
                            # Height is limiting factor
                            scale_height = max_height
                            scale_width = max_height * aspect_ratio
                    except Exception:
                        scale_width = max_width * 0.95
                        scale_height = max_height * 0.95
                else:
                    scale_width = max_width * 0.95
                    scale_height = max_height * 0.95
                
                # Ensure dimensions don't exceed max
                if scale_width > max_width:
                    scale_width = max_width
                if scale_height > max_height:
                    scale_height = max_height
                
                # Load image with calculated dimensions
                img = Image(str(BOOK_COVER), width=scale_width, height=scale_height)
                self.story.append(img)
            except Exception as e:
                print(f"Warning: Could not load cover image: {e}")
                # Fallback text
                self.story.append(Paragraph("Go for Newbies, 2026", self.styles["BookTitle"]))
                self.story.append(Spacer(1, 0.3 * inch))
                self.story.append(Paragraph("A Complete Professional Backend Engineering Curriculum", 
                                           self.styles["BookSubtitle"]))
        else:
            # Fallback if no cover image
            self.story.append(Paragraph("Go for Newbies, 2026", self.styles["BookTitle"]))
            self.story.append(Spacer(1, 0.3 * inch))
            self.story.append(Paragraph("A Complete Professional Backend Engineering Curriculum", 
                                       self.styles["BookSubtitle"]))
        
        self.story.append(PageBreak())

    def add_readme_content(self):
        """Add src/README.md content to the book"""
        readme_path = SRC_DIR / "README.md"
        
        if not readme_path.exists():
            print(f"Warning: {readme_path} not found")
            return
        
        # Read README content
        with open(readme_path, "r", encoding="utf-8", errors="ignore") as f:
            readme_content = f.read()
        
        # Convert markdown and add to story
        html_content = self._markdown_to_html(readme_content)
        self._parse_markdown_content(html_content)
        
        self.story.append(PageBreak())

    def add_introduction(self):
        """Add introduction based on README content"""
        readme_path = SRC_DIR / "README.md"
        
        if not readme_path.exists():
            print(f"Warning: {readme_path} not found")
            return
        
        # Read README content
        with open(readme_path, "r", encoding="utf-8", errors="ignore") as f:
            readme_content = f.read()
        
        # Add heading
        self.story.append(Paragraph("About This Book", self.styles["ChapterHeading"]))
        self.story.append(Spacer(1, 0.2 * inch))
        
        # Convert markdown and add to story
        html_content = self._markdown_to_html(readme_content)
        self._parse_markdown_content(html_content)
        
        self.story.append(PageBreak())

    def _transform_content(self, content):
        """Transform tutorial-style content to book-style"""
        # Remove exercise instructions
        content = re.sub(r'## Exercise \d+.*?\n', '', content)
        content = re.sub(r'### Task \d+.*?\n', '', content)
        
        # Transform challenge to learning objective
        content = re.sub(
            r'### Challenge: (.*?)\n',
            r'\n### Key Concept: \1\n',
            content
        )
        
        # Transform mini-project
        content = re.sub(
            r'## Mini Project:',
            r'## Practical Application:',
            content
        )
        
        # Clean up exercise references
        content = re.sub(
            r'Solve the exercises in `exercises\.md`.*?\n',
            '',
            content
        )
        
        return content

    def add_solutions(self):
        """Add solutions section with all solutions.go files from modules"""
        # Add page break before solutions
        self.story.append(PageBreak())
        
        # Add solutions main heading
        self.story.append(Paragraph("Solutions", self.styles["ChapterHeading"]))
        self.story.append(Spacer(1, 0.2 * inch))
        
        # Add intro paragraph
        intro = "This section contains the complete solutions from all modules. Each solution file is located in src/{module}/solutions.go"
        self.story.append(Paragraph(intro, self.styles["Normal"]))
        self.story.append(Spacer(1, 0.15 * inch))
        
        # Add solutions for each module
        for module in MODULES:
            chapter_title = CHAPTER_NAMES.get(module, module.replace("_", " ").title())
            solutions_file = SRC_DIR / module / "solutions.go"
            
            if solutions_file.exists():
                # Add module heading
                heading = f"{chapter_title} - Solutions"
                
                self.story.append(Paragraph(heading, self.styles["SectionHeading"]))
                self.story.append(Spacer(1, 0.1 * inch))
                
                # Add file location info
                location_text = f"<i>Source: src/{module}/solutions.go</i>"
                self.story.append(Paragraph(location_text, self.styles["Normal"]))
                self.story.append(Spacer(1, 0.08 * inch))
                
                # Read and add the solution code
                try:
                    with open(solutions_file, "r", encoding="utf-8", errors="ignore") as f:
                        code_content = f.read().strip()
                    
                    # Sanitize unicode and format code
                    code_content = self._sanitize_text(code_content)
                    
                    # Add code block with syntax highlighting hint
                    self.story.append(Preformatted(code_content, self.styles["CodeBlock"]))
                    self.story.append(Spacer(1, 0.15 * inch))
                except Exception as e:
                    error_msg = f"Error reading solutions: {str(e)}"
                    self.story.append(Paragraph(error_msg, self.styles["Normal"]))
                    self.story.append(Spacer(1, 0.1 * inch))

    def _get_anchor_id(self, chapter_name):
        """Convert chapter name to anchor ID"""
        return chapter_name.lower().replace(" ", "_").replace("-", "_")

    def add_chapter(self, module_name):
        """Add a chapter from a module - using markdown2 engine"""
        chapter_dir = SRC_DIR / module_name
        lesson_file = chapter_dir / "lesson.md"
        mini_project_file = chapter_dir / "mini_project.md"

        if not lesson_file.exists():
            print(f"Warning: {lesson_file} not found")
            return

        chapter_title = CHAPTER_NAMES.get(
            module_name, module_name.replace("_", " ").title()
        )
        self.current_chapter += 1

        # Read lesson content
        with open(lesson_file, "r", encoding="utf-8", errors="ignore") as f:
            lesson_content = f.read()

        # Record chapter anchor for TOC linking
        anchor_id = self._get_anchor_id(chapter_title)
        self.chapter_anchors[anchor_id] = len(self.story)

        # Add chapter heading
        self.story.append(Paragraph(chapter_title, self.styles["ChapterHeading"]))
        self.story.append(Spacer(1, 0.2 * inch))

        # Transform and add content using markdown2
        transformed_content = self._transform_content(lesson_content)
        html_content = self._markdown_to_html(transformed_content)
        self._parse_markdown_content(html_content)

        # Add mini-project if exists
        if mini_project_file.exists():
            with open(mini_project_file, "r", encoding="utf-8", errors="ignore") as f:
                project_content = f.read()

            self.story.append(Spacer(1, 0.2 * inch))
            self.story.append(
                Paragraph("Practical Project", self.styles["SectionHeading"])
            )
            self.story.append(Spacer(1, 0.1 * inch))

            transformed_project = self._transform_content(project_content)
            html_project = self._markdown_to_html(transformed_project)
            self._parse_markdown_content(html_project)

        self.story.append(PageBreak())

    def build_pdf(self):
        """Build the final PDF document"""

        print("Building PDF book with markdown2 engine...")
        print(f"Output: {OUTPUT_FILE}")

        # Collect all TOC entries FIRST (chapters + solutions)
        print("Collecting table of contents entries...")
        for module_name in MODULES:
            chapter_name = CHAPTER_NAMES.get(module_name, module_name.replace("_", " ").title())
            anchor_id = self._get_anchor_id(chapter_name)
            self.toc_entries.append((chapter_name, anchor_id))
        
        # Add solutions entries to TOC
        for module in MODULES:
            chapter_title = CHAPTER_NAMES.get(module, module.replace("_", " ").title())
            solutions_file = SRC_DIR / module / "solutions.go"
            if solutions_file.exists():
                heading = f"{chapter_title} - Solutions"
                anchor_id = self._get_anchor_id(f"solutions_{chapter_title}")
                self.toc_entries.append((heading, anchor_id))

        # Add title page
        print("Adding title page...")
        self.add_title_page()

        # Add introduction
        print("Adding introduction...")
        self.add_introduction()

        # Add table of contents
        print("Generating table of contents...")
        self.add_table_of_contents()

        # Add chapters
        print("Adding chapters...")
        for module in MODULES:
            print(f"   -> {CHAPTER_NAMES.get(module, module)}")
            self.add_chapter(module)

        # Add solutions section
        print("Adding solutions...")
        self.add_solutions()

        # Build PDF document
        print("Writing PDF file...")
        self.doc = SimpleDocTemplate(
            str(OUTPUT_FILE),
            pagesize=letter,
            rightMargin=MARGIN_RIGHT,
            leftMargin=MARGIN_LEFT,
            topMargin=MARGIN_TOP,
            bottomMargin=MARGIN_BOTTOM,
        )

        # Add page numbers and build
        self.doc.build(self.story, onFirstPage=self._add_page_number, onLaterPages=self._add_page_number)

        # Add clickable TOC links
        print("Adding clickable TOC navigation...")
        self._add_toc_links()

        print("PDF book generated successfully!")
        print(f"File: {OUTPUT_FILE}")
        print(f"Size: {OUTPUT_FILE.stat().st_size / (1024 * 1024):.2f} MB")

    def _add_toc_links(self):
        """Add clickable links from TOC to chapters using PyPDF2"""
        try:
            from PyPDF2 import PdfReader, PdfWriter
            from PyPDF2.generic import RectangleObject, NameObject, DictionaryObject, ArrayObject, NumberObject
            
            # Read the generated PDF
            pdf_reader = PdfReader(str(OUTPUT_FILE))
            pdf_writer = PdfWriter()
            
            # Add all pages to writer
            for page_num in range(len(pdf_reader.pages)):
                page = pdf_reader.pages[page_num]
                pdf_writer.add_page(page)
            
            # TOC is typically on page 3 (0-indexed: page 2)
            if len(pdf_reader.pages) > 2 and len(self.toc_entries) > 0:
                toc_page_idx = 2
                
                # Estimate y-position for each TOC entry (start from top of page)
                toc_y_start = 750  # approximate starting Y position
                line_height = 15
                
                # Add links from TOC entries to chapters
                for idx, (chapter_name, anchor_id) in enumerate(self.toc_entries):
                    # Calculate approximate page number for this chapter
                    # Chapters start on page 4 (0-indexed: 3)
                    chapter_page_idx = 3 + idx
                    
                    if chapter_page_idx < len(pdf_writer.pages):
                        # Create clickable rectangle area on TOC
                        y_position = toc_y_start - (idx * line_height)
                        
                        # Link rectangle: [left, bottom, right, top]
                        link_rect = RectangleObject([50, y_position - 8, 550, y_position + 8])
                        
                        # Create the action dictionary (simple goto page action)
                        action_dict = DictionaryObject()
                        action_dict[NameObject("/S")] = NameObject("/GoTo")
                        action_dict[NameObject("/D")] = ArrayObject([
                            pdf_writer.pages[chapter_page_idx],
                            NameObject("/XYZ"),
                            NumberObject(0),
                            NumberObject(792),
                            NumberObject(0)
                        ])
                        
                        # Create annotation dictionary
                        annot_dict = DictionaryObject()
                        annot_dict[NameObject("/Type")] = NameObject("/Annot")
                        annot_dict[NameObject("/Subtype")] = NameObject("/Link")
                        annot_dict[NameObject("/Rect")] = link_rect
                        annot_dict[NameObject("/Border")] = ArrayObject([NumberObject(0), NumberObject(0), NumberObject(0)])
                        annot_dict[NameObject("/A")] = action_dict
                        
                        # Add annotation to page
                        if "/Annots" not in pdf_writer.pages[toc_page_idx]:
                            pdf_writer.pages[toc_page_idx][NameObject("/Annots")] = ArrayObject()
                        
                        pdf_writer.pages[toc_page_idx]["/Annots"].append(annot_dict)
            
            # Write the modified PDF
            with open(str(OUTPUT_FILE), 'wb') as output_file:
                pdf_writer.write(output_file)
        except Exception as e:
            print(f"⚠️  Could not add interactive TOC links: {e}")

    def _add_page_number(self, canvas, doc):
        """Add page numbers to PDF"""
        canvas.saveState()
        canvas.setFont(BODY_FONT, 10)
        canvas.drawRightString(PAGE_WIDTH - MARGIN_RIGHT, MARGIN_BOTTOM / 2, f"Page {doc.page}")
        canvas.restoreState()


def main():
    """Main entry point"""
    try:
        builder = BookBuilder()
        builder.build_pdf()
        return 0
    except Exception as e:
        print(f"❌ Error building PDF: {e}")
        import traceback
        traceback.print_exc()
        return 1


if __name__ == "__main__":
    sys.exit(main())

    def _add_page_number(self, canvas, doc):
        """Add page numbers to the document"""
        canvas.setFont("Helvetica", 9)
        canvas.setFillColor(grey)

        page_num = doc.page
        canvas.drawString(
            PAGE_WIDTH - MARGIN_RIGHT - 0.5 * inch,
            MARGIN_BOTTOM * 0.5,
            f"Page {page_num}",
        )


def main():
    """Main entry point"""
    print("🚀 Go for Newbies, 2026 - PDF Book Generator")
    print("=" * 50)

    # Verify files exist
    if not SRC_DIR.exists():
        print(f"❌ Error: {SRC_DIR} not found")
        return

    # Build the book
    builder = BookBuilder()
    builder.build_pdf()

    print("=" * 50)
    print("📖 Your book is ready!")
    print(f"📍 Location: {OUTPUT_FILE.absolute()}")


if __name__ == "__main__":
    main()
    