import csv
import pymysql
import uuid

# MySQL Configuration
DB_HOST = "localhost"
DB_USER = "root"
DB_PASSWORD = "" # Empty password as provided
DB_NAME = "dintal_test_db"
CSV_FILE_PATH = "/Users/tianxufeng/Project/销售大师/SOP_Car.csv"

def init_db():
    print("Initiating Database Connection & Schema...")
    # First connect without db name to create it if not exists
    conn = pymysql.connect(host=DB_HOST, user=DB_USER, password=DB_PASSWORD)
    cursor = conn.cursor()
    cursor.execute(f"CREATE DATABASE IF NOT EXISTS {DB_NAME} CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;")
    conn.commit()
    conn.close()

    # Reconnect with DB Name
    conn = pymysql.connect(host=DB_HOST, user=DB_USER, password=DB_PASSWORD, database=DB_NAME)
    cursor = conn.cursor()

    # 1. 销售流转阶段实体表 (SalesProcessPhase)
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS ontology_sales_phase (
            phase_code VARCHAR(100) PRIMARY KEY,
            phase_name VARCHAR(255) NOT NULL,
            cognitive_domain VARCHAR(50) DEFAULT 'business_operation',
            weight VARCHAR(50)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
    """)

    # 2. SOP规则策略实体表 (SOPRule)
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS ontology_sop_rule (
            rule_id VARCHAR(100) PRIMARY KEY,
            indicator_name VARCHAR(255),
            standard_action TEXT,
            is_mandatory BOOLEAN,
            positive_script TEXT,
            ai_trigger_logic TEXT,
            voice_prompt_10char VARCHAR(100),
            cognitive_domain VARCHAR(50) DEFAULT 'business_operation'
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
    """)

    # 3. 关系表 (PHASE_HAS_SOP)
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS ontology_relation_phase_sop (
            relation_id VARCHAR(100) PRIMARY KEY,
            phase_code VARCHAR(100),
            rule_id VARCHAR(100),
            FOREIGN KEY (phase_code) REFERENCES ontology_sales_phase(phase_code),
            FOREIGN KEY (rule_id) REFERENCES ontology_sop_rule(rule_id)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
    """)
    conn.commit()
    return conn

def parse_and_import(conn):
    print(f"Reading CSV from {CSV_FILE_PATH}...")
    cursor = conn.cursor()

    current_phase_code = ""

    with open(CSV_FILE_PATH, mode='r', encoding='utf-8') as f:
        reader = csv.reader(f)
        header = next(reader) # skip row 1 header

        # Iterate over CSV
        for row in reader:
            if len(row) < 9:
                continue

            phase_raw = row[0].strip()
            weight = row[1].strip()
            indicator = row[2].strip()
            action = row[3].strip()
            is_mandatory_raw = row[4].strip().lower()
            must = True if is_mandatory_raw == 'must' else False
            script = row[5].strip()
            trigger_logic = row[7].strip()
            voice_prompt = row[8].strip()

            # Skip empty lines that don't have relevant indicators/actions
            if not indicator and not action:
                continue

            # Update Phase if current row specifies it, else carry over previous one
            if phase_raw:
                current_phase_code = phase_raw
                # Insert Phase (ignore if exists to prevent duplicates)
                try:
                    cursor.execute("""
                        INSERT IGNORE INTO ontology_sales_phase (phase_code, phase_name, weight)
                        VALUES (%s, %s, %s)
                    """, (current_phase_code, current_phase_code, weight))
                except Exception as e:
                    print(f"Error inserting phase {current_phase_code}: {e}")

            # Insert Rule if we have logic or script
            if indicator or action or script or trigger_logic:
                rule_id = f"RULE_{uuid.uuid4().hex[:8]}"

                cursor.execute("""
                    INSERT INTO ontology_sop_rule (rule_id, indicator_name, standard_action, is_mandatory, positive_script, ai_trigger_logic, voice_prompt_10char)
                    VALUES (%s, %s, %s, %s, %s, %s, %s)
                """, (rule_id, indicator, action, must, script, trigger_logic, voice_prompt))

                # Create Relationship between current Phase and this Rule
                if current_phase_code:
                    rel_id = f"REL_{uuid.uuid4().hex[:8]}"
                    cursor.execute("""
                        INSERT INTO ontology_relation_phase_sop (relation_id, phase_code, rule_id)
                        VALUES (%s, %s, %s)
                    """, (rel_id, current_phase_code, rule_id))

    conn.commit()
    print("Data parsing and import completed successfully!")

if __name__ == "__main__":
    try:
        connection = init_db()
        # Clean current tables to allow re-runs
        cursor = connection.cursor()
        cursor.execute("SET FOREIGN_KEY_CHECKS = 0;")
        cursor.execute("TRUNCATE TABLE ontology_relation_phase_sop;")
        cursor.execute("TRUNCATE TABLE ontology_sop_rule;")
        cursor.execute("TRUNCATE TABLE ontology_sales_phase;")
        cursor.execute("SET FOREIGN_KEY_CHECKS = 1;")

        parse_and_import(connection)
        connection.close()
    except Exception as err:
        print(f"Failed to execute: {err}")
