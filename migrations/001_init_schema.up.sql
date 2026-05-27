-- Sales Commitment Table
CREATE TABLE IF NOT EXISTS sales_commitments (
    id BIGSERIAL PRIMARY KEY,
    commitment_no VARCHAR(50) UNIQUE NOT NULL,
    customer_alias VARCHAR(200) NOT NULL,
    opportunity_no VARCHAR(50),
    commitment_kind VARCHAR(100) NOT NULL,
    promised_by VARCHAR(100) NOT NULL,
    promised_at TIMESTAMP NOT NULL,
    due_at TIMESTAMP NOT NULL,
    impact_level VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'open',
    deferral_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX idx_sales_commitments_commitment_no ON sales_commitments(commitment_no);
CREATE INDEX idx_sales_commitments_customer_alias ON sales_commitments(customer_alias);
CREATE INDEX idx_sales_commitments_deleted_at ON sales_commitments(deleted_at);

-- Fulfillment Proof Table
CREATE TABLE IF NOT EXISTS fulfillment_proofs (
    id BIGSERIAL PRIMARY KEY,
    proof_no VARCHAR(50) UNIQUE NOT NULL,
    commitment_id BIGINT NOT NULL,
    commitment_no VARCHAR(50) NOT NULL,
    proof_channel VARCHAR(100) NOT NULL,
    customer_acknowledged BOOLEAN DEFAULT FALSE,
    provided_at TIMESTAMP NOT NULL,
    proof_summary TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_fulfillment_proofs_commitment FOREIGN KEY (commitment_id) REFERENCES sales_commitments(id) ON DELETE CASCADE
);

CREATE INDEX idx_fulfillment_proofs_proof_no ON fulfillment_proofs(proof_no);
CREATE INDEX idx_fulfillment_proofs_commitment_id ON fulfillment_proofs(commitment_id);
CREATE INDEX idx_fulfillment_proofs_commitment_no ON fulfillment_proofs(commitment_no);
CREATE INDEX idx_fulfillment_proofs_deleted_at ON fulfillment_proofs(deleted_at);

-- Reminder Schedule Table
CREATE TABLE IF NOT EXISTS reminder_schedules (
    id BIGSERIAL PRIMARY KEY,
    schedule_no VARCHAR(50) UNIQUE NOT NULL,
    commitment_id BIGINT NOT NULL,
    commitment_no VARCHAR(50) NOT NULL,
    remind_at TIMESTAMP NOT NULL,
    reminder_reason VARCHAR(200),
    sent_flag BOOLEAN DEFAULT FALSE,
    acknowledged_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_reminder_schedules_commitment FOREIGN KEY (commitment_id) REFERENCES sales_commitments(id) ON DELETE CASCADE
);

CREATE INDEX idx_reminder_schedules_schedule_no ON reminder_schedules(schedule_no);
CREATE INDEX idx_reminder_schedules_commitment_id ON reminder_schedules(commitment_id);
CREATE INDEX idx_reminder_schedules_commitment_no ON reminder_schedules(commitment_no);
CREATE INDEX idx_reminder_schedules_deleted_at ON reminder_schedules(deleted_at);

-- Deferral Request Table
CREATE TABLE IF NOT EXISTS deferral_requests (
    id BIGSERIAL PRIMARY KEY,
    request_no VARCHAR(50) UNIQUE NOT NULL,
    commitment_id BIGINT NOT NULL,
    commitment_no VARCHAR(50) NOT NULL,
    old_due_at TIMESTAMP NOT NULL,
    requested_due_at TIMESTAMP NOT NULL,
    reason_text TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    approved_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_deferral_requests_commitment FOREIGN KEY (commitment_id) REFERENCES sales_commitments(id) ON DELETE CASCADE
);

CREATE INDEX idx_deferral_requests_request_no ON deferral_requests(request_no);
CREATE INDEX idx_deferral_requests_commitment_id ON deferral_requests(commitment_id);
CREATE INDEX idx_deferral_requests_commitment_no ON deferral_requests(commitment_no);
CREATE INDEX idx_deferral_requests_deleted_at ON deferral_requests(deleted_at);

-- Escalation Case Table
CREATE TABLE IF NOT EXISTS escalation_cases (
    id BIGSERIAL PRIMARY KEY,
    case_no VARCHAR(50) UNIQUE NOT NULL,
    commitment_id BIGINT NOT NULL,
    commitment_no VARCHAR(50) NOT NULL,
    escalation_level INTEGER NOT NULL,
    triggered_by_rule VARCHAR(200),
    owner_manager VARCHAR(100),
    status VARCHAR(20) DEFAULT 'open',
    closed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_escalation_cases_commitment FOREIGN KEY (commitment_id) REFERENCES sales_commitments(id) ON DELETE CASCADE
);

CREATE INDEX idx_escalation_cases_case_no ON escalation_cases(case_no);
CREATE INDEX idx_escalation_cases_commitment_id ON escalation_cases(commitment_id);
CREATE INDEX idx_escalation_cases_commitment_no ON escalation_cases(commitment_no);
CREATE INDEX idx_escalation_cases_deleted_at ON escalation_cases(deleted_at);

-- Risk Rollup Table
CREATE TABLE IF NOT EXISTS risk_rollups (
    id BIGSERIAL PRIMARY KEY,
    rollup_no VARCHAR(50) UNIQUE NOT NULL,
    customer_alias VARCHAR(200) NOT NULL,
    overdue_high_impact INTEGER DEFAULT 0,
    open_commitments INTEGER DEFAULT 0,
    next_due_at TIMESTAMP,
    calculated_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX idx_risk_rollups_rollup_no ON risk_rollups(rollup_no);
CREATE INDEX idx_risk_rollups_customer_alias ON risk_rollups(customer_alias);
CREATE INDEX idx_risk_rollups_deleted_at ON risk_rollups(deleted_at);
