CREATE TABLE vehicle_replicas (
    id UUID PRIMARY KEY, price DECIMAL, status VARCHAR
);
CREATE TABLE sales (
    id UUID PRIMARY KEY, vehicle_id UUID REFERENCES vehicle_replicas(id), buyer_cpf VARCHAR, payment_code VARCHAR, status VARCHAR, created_at TIMESTAMP
);