import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';

/// The marker that says whether a construct this app would not follow could be
/// hiding part of the answer.
///
/// The difference is computable, so it is computed rather than left to the
/// reader: a construct on a cell that is already in the chain cannot have hidden
/// that cell, and one on a cell that is not could be hiding it and everything
/// downstream of it. Only the second kind is worth acting on, and this is what
/// separates them on screen.
class HidingChip extends StatelessWidget {
  const HidingChip({required this.hidden, super.key});

  final bool hidden;

  static const String hidingLabel = 'Could be hiding a chain';
  static const String coveredLabel = 'Cannot be hiding this cell';

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final background =
        hidden ? palette.hidingBackground : palette.coveredBackground;
    final foreground = hidden ? palette.hidingText : palette.coveredText;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: foreground),
      ),
      child: Text(
        hidden ? hidingLabel : coveredLabel,
        style: TextStyle(
          color: foreground,
          fontSize: 12,
          fontWeight: FontWeight.w700,
        ),
      ),
    );
  }
}

/// One finding, with where it is, what was found, the text it was read out of,
/// and what it leaves open.
///
/// The last of those is the reason this app exists and it is never collapsed
/// away: a finding that does not say what it fails to settle is a finding a
/// reader will over-read.
class FindingCard extends StatelessWidget {
  const FindingCard({required this.finding, super.key});

  final TraceFinding finding;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Wrap(
              spacing: 8,
              runSpacing: 6,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: <Widget>[
                Text(finding.location, style: figureStyle),
                Text(
                  finding.constructCode,
                  style: TextStyle(
                    color: palette.primary,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (finding.kind == FindingKind.downstream)
                  Text('step ${finding.depth}',
                      style: TextStyle(color: palette.mutedText)),
                if (finding.kind == FindingKind.unfollowed)
                  HidingChip(hidden: finding.hidden),
              ],
            ),
            const SizedBox(height: 6),
            Text(finding.detail),
            if (finding.evidence.isNotEmpty) ...<Widget>[
              const SizedBox(height: 6),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
                decoration: BoxDecoration(
                  border: Border.all(color: palette.border),
                  borderRadius: BorderRadius.circular(6),
                ),
                child: Text(
                  finding.evidence,
                  style: const TextStyle(
                    fontFamily: 'monospace',
                    fontFamilyFallback: <String>['Courier'],
                    fontSize: 13,
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(
                  'read from ${finding.part}',
                  style: TextStyle(color: palette.mutedText, fontSize: 12),
                ),
              ),
            ],
            if (finding.leavesOpen.isNotEmpty) ...<Widget>[
              const SizedBox(height: 8),
              Text(
                'Leaves open',
                style: TextStyle(
                  color: palette.mutedText,
                  fontSize: 12,
                  fontWeight: FontWeight.w700,
                  letterSpacing: 0.4,
                ),
              ),
              Text(finding.leavesOpen),
            ],
            if (finding.guidance.isNotEmpty) ...<Widget>[
              const SizedBox(height: 6),
              Text(
                'By hand: ${finding.guidance}',
                style: TextStyle(color: palette.mutedText),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// A section of the report: a heading, a count, and a line that says what an
/// empty section means.
///
/// The empty line is not decoration. A section that renders as nothing at all
/// reads as "there was nothing to say here", and for the first section of this
/// report the difference between "nothing was declined" and "nothing was
/// checked" is the whole of what a reader needs.
class FindingSection extends StatelessWidget {
  const FindingSection({
    required this.title,
    required this.emptyMessage,
    required this.findings,
    this.note,
    super.key,
  });

  final String title;
  final String emptyMessage;
  final String? note;
  final List<TraceFinding> findings;

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        const SizedBox(height: 16),
        Text(
          '$title (${findings.length})',
          style: Theme.of(context).textTheme.titleMedium,
        ),
        if (note != null)
          Padding(
            padding: const EdgeInsets.only(top: 2),
            child: Text(note!, style: TextStyle(color: palette.mutedText)),
          ),
        const SizedBox(height: 4),
        if (findings.isEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Text(emptyMessage, style: TextStyle(color: palette.mutedText)),
          ),
        for (final f in findings) FindingCard(finding: f),
      ],
    );
  }
}
