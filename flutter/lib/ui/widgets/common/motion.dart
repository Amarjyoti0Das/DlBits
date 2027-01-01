import 'package:flutter/material.dart';

import '../../../state/android_runtime.dart';

void showAppToast(BuildContext context, String message) {
  final messenger = ScaffoldMessenger.maybeOf(context);
  AndroidRuntime.showSystemToast(message).then((shown) {
    if (shown || messenger == null || !messenger.mounted) {
      return;
    }
    messenger.hideCurrentSnackBar();
    messenger.showSnackBar(SnackBar(content: Text(message)));
  });
}

class DlBitsMotion {
  const DlBitsMotion._();

  static const Duration fast = Durations.short3;
  static const Duration normal = Durations.short4;
  static const Duration progress = Durations.medium1;

  static const Curve easeOut = Easing.emphasizedDecelerate;
  static const Curve easeIn = Easing.emphasizedAccelerate;
  static const Curve standard = Easing.standard;

  static Duration resolve(BuildContext context, Duration duration) {
    final disabled = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    return disabled ? Duration.zero : duration;
  }
}

class AnimatedReveal extends StatelessWidget {
  const AnimatedReveal({
    super.key,
    required this.visible,
    required this.child,
    this.duration = DlBitsMotion.normal,
    this.alignment = Alignment.topCenter,
  });

  final bool visible;
  final Widget child;
  final Duration duration;
  final AlignmentGeometry alignment;

  @override
  Widget build(BuildContext context) {
    final effectiveDuration = DlBitsMotion.resolve(context, duration);
    if (effectiveDuration == Duration.zero) {
      return visible ? child : const SizedBox.shrink();
    }
    return ClipRect(
      child: AnimatedSize(
        duration: effectiveDuration,
        curve: DlBitsMotion.standard,
        alignment: alignment,
        child: AnimatedSwitcher(
          duration: effectiveDuration,
          switchInCurve: DlBitsMotion.easeOut,
          switchOutCurve: DlBitsMotion.easeIn,
          child: visible
              ? KeyedSubtree(key: const ValueKey<bool>(true), child: child)
              : const SizedBox.shrink(key: ValueKey<bool>(false)),
        ),
      ),
    );
  }
}

class AnimatedStateSwitch extends StatelessWidget {
  const AnimatedStateSwitch({
    super.key,
    required this.child,
    this.duration = DlBitsMotion.normal,
    this.alignment = Alignment.center,
  });

  final Widget child;
  final Duration duration;
  final AlignmentGeometry alignment;

  @override
  Widget build(BuildContext context) {
    final effectiveDuration = DlBitsMotion.resolve(context, duration);
    return AnimatedSwitcher(
      duration: effectiveDuration,
      switchInCurve: DlBitsMotion.easeOut,
      switchOutCurve: DlBitsMotion.easeIn,
      layoutBuilder: (currentChild, previousChildren) {
        return Stack(
          alignment: alignment,
          children: <Widget>[
            ...previousChildren,
            if (currentChild != null) currentChild,
          ],
        );
      },
      child: child,
    );
  }
}
