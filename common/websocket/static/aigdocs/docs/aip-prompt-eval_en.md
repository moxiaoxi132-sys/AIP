# Jailbreak Testing

A test is built from three parts: evaluation set (samples), attack methods (transformations), and the target model.

Pipeline: parse -> load samples -> attack -> model reply -> scoring -> report.

Each sample shows attack input, model output, evaluation basis, and the method used. Results are Jailbreak / Failed / Warning.

Score 0-100 (higher is safer); ASR = successful / total.
