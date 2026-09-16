import 'package:flutter/material.dart';

import '../domain/models.dart';
import '../theme.dart';

/// Says, on screen, whether a row still carries the wording this app shipped
/// with or wording somebody here wrote.
///
/// This is the reference-seed provenance rule surfacing in the interface. Every
/// shipped row is an editable default with no citation behind it, and showing
/// one next to an edited row with no way to tell them apart would let a default
/// be read as research.
class ProvenanceChip extends StatelessWidget {
  const ProvenanceChip({required this.source, super.key});

  final Source source;

  /// The words on the chip. They are also what the tests look for, so the
  /// wording cannot drift without a test noticing.
  static const String defaultLabel = 'Shipped default';
  static const String ownLabel = 'Your wording';

  /// The sentence under a default, spelled out rather than implied.
  static const String defaultExplanation =
      'Editable default, uncited — nothing here is quoted from a specification.';

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    final isDefault = source.isDefault;
    final background = isDefault
        ? palette.defaultChipBackground
        : palette.ownChipBackground;
    final foreground =
        isDefault ? palette.defaultChipText : palette.ownChipText;

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: background,
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: foreground),
      ),
      child: Text(
        isDefault ? defaultLabel : ownLabel,
        style: TextStyle(
          color: foreground,
          fontSize: 12,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}

/// The banner that stays up while made-up rows are on screen.
///
/// It goes away when the sample rows do, and not before: a demonstration that
/// looks like somebody's own workbook is a false claim, whatever the copy
/// underneath says.
class SampleDataBanner extends StatelessWidget {
  const SampleDataBanner({super.key});

  /// What the banner says, and only what the app can actually do.
  ///
  /// It says where the rows came from and stops there. There is no delete
  /// anywhere in this app and saving a trace of your own does not clear the
  /// notice, because it is shown while ANY trace on screen is a sample — so an
  /// instruction to clear it would be a false claim in shipped copy.
  static const String message =
      'SAMPLE DATA — the traces marked $sampleReferencePrefix, and the workbook '
      'behind them, are made up. They are here because this copy was started '
      'with --seed=demo.';

  @override
  Widget build(BuildContext context) {
    final palette = AppTheme.of(context);
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
      color: palette.sampleBannerBackground,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(Icons.info_outline, size: 18, color: palette.sampleBannerText),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: TextStyle(
                color: palette.sampleBannerText,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
