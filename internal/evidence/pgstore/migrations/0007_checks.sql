ALTER TABLE jobs ADD CONSTRAINT jobs_status_check CHECK (status IN ('planned','queued','running','succeeded','partial','failed','cancelled','unknown','rejected'));
ALTER TABLE host_results ADD CONSTRAINT host_results_status_check CHECK (status IN ('pending','running','ok','changed','failed','unknown','cancelled','rejected','skipped_unsupported'));
ALTER TABLE host_results ADD CONSTRAINT host_results_verification_check CHECK (verification IN ('','verified','unverified','contradicted'));
