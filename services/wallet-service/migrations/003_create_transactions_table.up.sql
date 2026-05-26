CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    sender_wallet_id UUID NOT NULL,

    receiver_wallet_id UUID NOT NULL,

    amount DECIMAL(18,2) NOT NULL,

    status VARCHAR(50) DEFAULT 'SUCCESS',

    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT fk_sender_wallet
        FOREIGN KEY(sender_wallet_id)
        REFERENCES wallets(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_receiver_wallet
        FOREIGN KEY(receiver_wallet_id)
        REFERENCES wallets(id)
        ON DELETE CASCADE
);